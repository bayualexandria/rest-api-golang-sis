package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Absensi harian dan pencatatan manual Sakit / Izin / Alpa
//
//   GET  /api/absensi/harian?kelas_id=1[&tanggal=YYYY-MM-DD]   (admin, wali kelas)
//   POST /api/absensi/manual                                   (admin, wali kelas)
//        { "siswa_kelas_id": 1, "tanggal": "2026-12-03", "status": "S|I|A", "keterangan": "..." }
//
// Status HADIR hanya lewat pemindaian QR (agar jam masuk/pulang tercatat).
// Hari Minggu dan hari libur tidak bisa dicatat.
// =====================================================================

type AbsensiHarianItem struct {
	SiswaKelasID uint64  `json:"siswa_kelas_id"`
	Nis          int     `json:"nis"`
	Nama         string  `json:"nama"`
	Kode         *string `json:"kode"`
	NamaStatus   *string `json:"nama_status"`
	JamMasuk     *string `json:"jam_masuk"`
	JamKeluar    *string `json:"jam_keluar"`
	Keterangan   *string `json:"keterangan"`
	AbsensiId    *uint64 `json:"absensi_id"`
	AdaLampiran  bool    `json:"ada_lampiran"`
}

func parseTanggalAbsensi(raw string) (time.Time, bool) {
	if raw == "" {
		return services.TanggalSekolah(time.Now()), true
	}
	t, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func GetAbsensiHarian(c *gin.Context) {
	kelasID, err := strconv.ParseUint(c.Query("kelas_id"), 10, 64)
	if err != nil || kelasID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Parameter kelas_id wajib diisi", "status": 400})
		return
	}

	tanggal, ok := parseTanggalAbsensi(c.Query("tanggal"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal harus berformat YYYY-MM-DD", "status": 400})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}
	if !bolehAksesKelas(user, kelasID) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda tidak memiliki akses ke kelas ini", "status": 403})
		return
	}

	semester, pesan := resolveSemester("")
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	libur, alasan, err := services.CekHariLibur(config.DB, tanggal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa hari libur", "status": 500})
		return
	}

	data := []AbsensiHarianItem{}
	if err := config.DB.Table("siswa_kelas").
		Select(`siswa_kelas.id AS siswa_kelas_id,
			siswa.nis AS nis,
			siswa.nama AS nama,
			status_kehadiran.kode AS kode,
			status_kehadiran.nama_status AS nama_status,
			absensi_siswa.jam_masuk AS jam_masuk,
			absensi_siswa.jam_keluar AS jam_keluar,
			absensi_siswa.keterangan AS keterangan,
			absensi_siswa.id AS absensi_id,
			CASE WHEN absensi_siswa.lampiran IS NULL THEN 0 ELSE 1 END AS ada_lampiran`).
		Joins("JOIN siswa ON siswa.id = siswa_kelas.siswa_id").
		Joins("LEFT JOIN absensi_siswa ON absensi_siswa.siswa_kelas_id = siswa_kelas.id AND absensi_siswa.tanggal = ?", tanggal).
		Joins("LEFT JOIN status_kehadiran ON status_kehadiran.id = absensi_siswa.status_kehadiran_id").
		Where("siswa_kelas.kelas_id = ?", kelasID).
		Where("siswa_kelas.tahun_ajaran_id = ?", semester.TahunAjaranID).
		Where("siswa_kelas.status = ?", "aktif").
		Where("siswa.deleted_at IS NULL").
		Order("siswa.nama ASC").
		Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil absensi harian", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"message":     "Absensi harian berhasil ditampilkan",
		"data":        data,
		"tanggal":     tanggal.Format("2006-01-02"),
		"ada_absensi": !libur,
		"alasan":      alasan,
		"status":      200,
	})
}

type absensiManualRequest struct {
	SiswaKelasID uint64 `json:"siswa_kelas_id" form:"siswa_kelas_id" binding:"required"`
	Tanggal      string `json:"tanggal" form:"tanggal" binding:"required"`
	Status       string `json:"status" form:"status" binding:"required,oneof=S I A"`
	Keterangan   string `json:"keterangan" form:"keterangan"`
}

// SetAbsensiManual mencatat Sakit, Izin, atau Alpa. Permintaan boleh JSON atau
// multipart (untuk surat). Sakit wajib melampirkan surat (PDF, JPG, PNG); Izin
// boleh dengan atau tanpa surat.
func SetAbsensiManual(c *gin.Context) {
	var req absensiManualRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Siswa, tanggal, dan status (S, I, atau A) wajib diisi", "status": 400})
		return
	}

	tanggal, ok := parseTanggalAbsensi(req.Tanggal)
	if !ok || req.Tanggal == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal harus berformat YYYY-MM-DD", "status": 400})
		return
	}
	if tanggal.After(services.TanggalSekolah(time.Now())) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal tidak boleh di masa depan", "status": 400})
		return
	}

	libur, alasan, err := services.CekHariLibur(config.DB, tanggal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa hari libur", "status": 500})
		return
	}
	if libur {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tidak ada absensi pada tanggal ini (" + alasan + ")", "status": 400})
		return
	}

	var siswaKelas models.SiswaKelas
	if err := config.DB.Where("id = ?", req.SiswaKelasID).First(&siswaKelas).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Data siswa kelas tidak ditemukan", "status": 404})
		return
	}
	if siswaKelas.Status != "aktif" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Siswa tidak berstatus aktif pada kelas ini", "status": 400})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}
	if !bolehAksesKelas(user, siswaKelas.KelasID) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda tidak memiliki akses ke kelas ini", "status": 403})
		return
	}

	var semester models.Semester
	if err := config.DB.
		Where("tahun_ajaran_id = ?", siswaKelas.TahunAjaranID).
		Where("is_active = ?", true).
		First(&semester).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Semester aktif tidak ditemukan", "status": 400})
		return
	}

	var status models.StatusKehadiran
	if err := config.DB.Where("kode = ?", req.Status).First(&status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Status kehadiran kode " + req.Status + " tidak ditemukan", "status": 500})
		return
	}

	keterangan := strings.TrimSpace(req.Keterangan)
	var ket interface{}
	if keterangan != "" {
		ket = keterangan
	}

	var existing models.AbsensiSiswa
	errCari := config.DB.
		Where("siswa_kelas_id = ?", siswaKelas.ID).
		Where("tanggal = ?", tanggal).
		First(&existing).Error
	ada := errCari == nil
	if errCari != nil && errCari != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa absensi", "error": errCari.Error(), "status": 500})
		return
	}
	if ada && existing.JamMasuk != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Siswa tercatat hadir lewat pemindaian (masuk pukul " + potongJam(existing.JamMasuk) + "), tidak bisa diubah", "status": 409})
		return
	}

	// Surat: Sakit wajib, Izin opsional, Alpa tidak memakai surat.
	file, _ := c.FormFile("lampiran")
	if req.Status == "A" {
		file = nil
	}
	lampiranLama := ada && existing.Lampiran != nil
	if req.Status == "S" && file == nil && !lampiranLama {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Surat sakit wajib diunggah (PDF, JPG, atau PNG)", "status": 400})
		return
	}

	lampiranBaru := ""
	if file != nil {
		rel, errSimpan := simpanSurat(file, siswaKelas.ID, tanggal)
		if errSimpan != nil {
			var pesan errSurat
			if errors.As(errSimpan, &pesan) {
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": pesan.Error(), "status": 400})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan surat", "status": 500})
			return
		}
		lampiranBaru = rel
	}

	var errDB error
	if ada {
		data := map[string]interface{}{
			"status_kehadiran_id": status.ID,
			"keterangan":          ket,
		}
		if req.Status == "A" {
			data["lampiran"] = nil
		} else if lampiranBaru != "" {
			data["lampiran"] = lampiranBaru
		}
		errDB = config.DB.Model(&models.AbsensiSiswa{}).Where("id = ?", existing.ID).Updates(data).Error
	} else {
		var ketPtr *string
		if keterangan != "" {
			ketPtr = &keterangan
		}
		baru := models.AbsensiSiswa{
			SiswaKelasID:      siswaKelas.ID,
			SemesterID:        semester.Id,
			StatusKehadiranID: status.ID,
			Tanggal:           tanggal,
			Keterangan:        ketPtr,
		}
		if lampiranBaru != "" {
			baru.Lampiran = &lampiranBaru
		}
		errDB = config.DB.Create(&baru).Error
	}
	if errDB != nil {
		hapusSurat(lampiranBaru)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan absensi", "error": errDB.Error(), "status": 500})
		return
	}

	// Surat lama dihapus bila diganti atau status berubah menjadi Alpa.
	if lampiranLama && (lampiranBaru != "" || req.Status == "A") {
		hapusSurat(*existing.Lampiran)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Absensi " + status.NamaStatus + " berhasil disimpan",
		"status":  200,
	})
}
