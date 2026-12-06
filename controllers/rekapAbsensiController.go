package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// RekapAbsensiSiswa adalah ringkasan kehadiran satu siswa.
type RekapAbsensiSiswa struct {
	Nis   int    `json:"nis"`
	Nama  string `json:"nama"`
	Hadir int    `json:"hadir"` // hari hadir, termasuk yang terlambat
	Terlambat int `json:"terlambat"` // dari hari hadir, berapa yang terlambat
	Sakit int    `json:"sakit"`
	Izin  int    `json:"izin"`
	Alpa  int    `json:"alpa"`
	Total int    `json:"total"`
}

// kondisiBukanMinggu menghasilkan kondisi SQL "kolom bukan hari Minggu"
// sesuai jenis database yang dipakai.
func kondisiBukanMinggu(kolom string) string {
	switch config.DB.Dialector.Name() {
	case "sqlite":
		return "strftime('%w', " + kolom + ") <> '0'"
	case "postgres":
		return "EXTRACT(DOW FROM " + kolom + ") <> 0"
	default: // mysql
		return "DAYOFWEEK(" + kolom + ") <> 1"
	}
}

// GetRekapAbsensi menampilkan rekap kehadiran seluruh siswa aktif pada satu kelas.
//
// GET /api/absensi/rekap?kelas_id=1[&semester_id=2][&mulai=2026-08-01][&selesai=2026-08-31]
//
//   - kelas_id    : wajib (id pada tabel kelas)
//   - semester_id : opsional, default semester yang sedang aktif
//   - mulai/selesai : opsional, format YYYY-MM-DD (rentang tanggal, inklusif)
func GetRekapAbsensi(c *gin.Context) {
	kelasID, errKelas := strconv.ParseUint(c.Query("kelas_id"), 10, 64)
	if errKelas != nil || kelasID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Parameter kelas_id wajib diisi",
			"status":  400,
		})
		return
	}

	// ------------------------------------------------------------
	// Tentukan semester (default: semester aktif)
	// ------------------------------------------------------------
	var semester models.Semester

	if rawSemester := c.Query("semester_id"); rawSemester != "" {
		semesterID, errSemester := strconv.ParseUint(rawSemester, 10, 64)
		if errSemester != nil || semesterID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Parameter semester_id tidak valid",
				"status":  400,
			})
			return
		}

		if err := config.DB.Where("id = ?", semesterID).First(&semester).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Semester tidak ditemukan",
				"status":  404,
			})
			return
		}
	} else {
		if err := config.DB.Where("is_active = ?", true).First(&semester).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Semester aktif tidak ditemukan",
				"status":  404,
			})
			return
		}
	}

	// ------------------------------------------------------------
	// Kondisi join absensi (semester + rentang tanggal opsional).
	// Dipasang pada LEFT JOIN supaya siswa tanpa data tetap tampil (0).
	// ------------------------------------------------------------
	joinAbsensi := "LEFT JOIN absensi_siswa ON absensi_siswa.siswa_kelas_id = siswa_kelas.id AND absensi_siswa.semester_id = ?"
	joinArgs := []interface{}{semester.Id}

	// Hari Minggu dan hari libur tidak dihitung (HADIR maupun ALPA).
	joinAbsensi += " AND absensi_siswa.tanggal NOT IN (SELECT tanggal FROM hari_libur)"
	joinAbsensi += " AND " + kondisiBukanMinggu("absensi_siswa.tanggal")

	lokasi := time.Now().Location()

	if mulai := c.Query("mulai"); mulai != "" {
		tMulai, err := time.ParseInLocation("2006-01-02", mulai, lokasi)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Format mulai harus YYYY-MM-DD",
				"status":  400,
			})
			return
		}
		joinAbsensi += " AND absensi_siswa.tanggal >= ?"
		joinArgs = append(joinArgs, tMulai)
	}

	if selesai := c.Query("selesai"); selesai != "" {
		tSelesai, err := time.ParseInLocation("2006-01-02", selesai, lokasi)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Format selesai harus YYYY-MM-DD",
				"status":  400,
			})
			return
		}
		joinAbsensi += " AND absensi_siswa.tanggal <= ?"
		joinArgs = append(joinArgs, tSelesai)
	}

	// ------------------------------------------------------------
	// Hitung rekap per siswa
	// ------------------------------------------------------------
	data := []RekapAbsensiSiswa{}

	err := config.DB.Table("siswa_kelas").
		Select(`siswa.nis AS nis,
			siswa.nama AS nama,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode IN ('H', 'T') THEN 1 ELSE 0 END), 0) AS hadir,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'T' THEN 1 ELSE 0 END), 0) AS terlambat,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'S' THEN 1 ELSE 0 END), 0) AS sakit,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'I' THEN 1 ELSE 0 END), 0) AS izin,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'A' THEN 1 ELSE 0 END), 0) AS alpa,
			COUNT(absensi_siswa.id) AS total`).
		Joins("JOIN siswa ON siswa.id = siswa_kelas.siswa_id").
		Joins(joinAbsensi, joinArgs...).
		Joins("LEFT JOIN status_kehadiran ON status_kehadiran.id = absensi_siswa.status_kehadiran_id").
		Where("siswa_kelas.kelas_id = ?", kelasID).
		Where("siswa_kelas.tahun_ajaran_id = ?", semester.TahunAjaranID).
		Where("siswa_kelas.status = ?", "aktif").
		Where("siswa.deleted_at IS NULL").
		Group("siswa.id, siswa.nis, siswa.nama").
		Order("siswa.nama ASC").
		Scan(&data).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil rekap absensi",
			"error":   err.Error(),
			"status":  500,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Rekap absensi berhasil ditampilkan",
		"data":          data,
		"total":         len(data),
		"semester_id":   semester.Id,
		"nama_semester": semester.NamaSemester,
		"status":        200,
	})
}
