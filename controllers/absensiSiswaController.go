package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"net/http"
	"strconv"
	"strings"
	"time"

	absensisiswa "backend-api/validations/absensiSiswa"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AbsensiTampilData struct {
	Name         string `json:"name"`
	Nis          int    `json:"nis"`
	NamaKelas    string `json:"nama_kelas"`
	Jurusan      string `json:"jurusan"`
	ImageProfile string `json:"image_profile"`
	Jenis        string `json:"jenis"`  // masuk | pulang
	Jam          string `json:"jam"`    // HH:MM:SS (zona sekolah)
	Status       string `json:"status"` // HADIR
	JamMasuk     string `json:"jam_masuk"`
	JamPulang    string `json:"jam_pulang"`

	Terlambat      bool `json:"terlambat"`
	MenitTerlambat int  `json:"menit_terlambat"`
}

type GetDataAbsensiSiswaStuct struct {
	Id uint64 `json:"id"`
}

func GetDataAbsensiSiswa(c *gin.Context) {

}

func tolakAbsensi(c *gin.Context, kode int, pesan string) {
	c.JSON(kode, gin.H{
		"success": false,
		"message": pesan,
	})
}

func potongJam(jam *string) string {
	if jam == nil {
		return ""
	}
	if len(*jam) >= 5 {
		return (*jam)[:5]
	}
	return *jam
}

// AddAbsensiSiswa mencatat absensi masuk atau pulang lewat pemindaian QR (NIS).
//
//	POST /api/absensi   { "nis": "...", "jenis": "masuk" | "pulang" }
//
// Hari Minggu dan hari libur tidak ada absensi (HADIR maupun ALPA).
func AddAbsensiSiswa(c *gin.Context) {

	var request absensisiswa.AddAbsensiValidation

	if err := c.ShouldBind(&request); err != nil {

		msg := absensisiswa.TranslateAddAbsensiError(err)
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": msg,
		})

		return
	}

	jenis := request.Jenis
	if jenis == "" {
		jenis = "masuk"
	}

	// =====================================================
	// Waktu dan tanggal menurut zona sekolah
	// =====================================================
	now := time.Now().In(services.ZonaSekolah())
	tanggalDB := services.TanggalSekolah(now)
	jamSekarang := now.Format("15:04:05")

	// =====================================================
	// Hari Minggu / hari libur: tidak ada absensi
	// =====================================================
	libur, alasan, err := services.CekHariLibur(config.DB, tanggalDB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal memeriksa hari libur",
			"error":   err.Error(),
		})
		return
	}
	if libur {
		tolakAbsensi(c, http.StatusBadRequest, "Tidak ada absensi hari ini ("+alasan+")")
		return
	}

	// =====================================================
	// Siswa
	// =====================================================
	var siswa models.Siswa

	if err := config.DB.Where("nis = ?", request.Nis).First(&siswa).Error; err != nil {
		tolakAbsensi(c, http.StatusNotFound, "Data siswa tidak ditemukan")
		return
	}

	// =====================================================
	// Cari siswa kelas
	// =====================================================
	var siswaKelas models.SiswaKelas

	if err := config.DB.Where("siswa_id =?", siswa.Id).First(&siswaKelas).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			tolakAbsensi(c, http.StatusNotFound, "Data siswa kelas tidak ditemukan")
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil data siswa kelas",
			"error":   err.Error(),
		})

		return
	}

	if siswaKelas.Status != "aktif" {
		tolakAbsensi(c, http.StatusBadRequest, "Siswa tidak berstatus aktif pada kelas ini")
		return
	}

	// =====================================================
	// Semester aktif
	// =====================================================
	var semester models.Semester

	if err := config.DB.
		Where("tahun_ajaran_id = ?", siswaKelas.TahunAjaranID).
		Where("is_active = ?", true).
		First(&semester).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			tolakAbsensi(c, http.StatusBadRequest, "Semester aktif tidak ditemukan")
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil semester aktif",
			"error":   err.Error(),
		})

		return
	}

	// =====================================================
	// Absensi siswa pada tanggal ini
	// =====================================================
	var existing models.AbsensiSiswa
	ada := true

	if err := config.DB.
		Where("siswa_kelas_id = ?", siswaKelas.ID).
		Where("tanggal = ?", tanggalDB).
		First(&existing).Error; err != nil {

		if err != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Gagal memeriksa absensi",
				"error":   err.Error(),
			})
			return
		}
		ada = false
	}

	var kelas models.Kelas
	if err := config.DB.Where("id = ?", siswaKelas.KelasID).First(&kelas).Error; err != nil {
		tolakAbsensi(c, http.StatusNotFound, "Data kelas tidak ditemukan")
		return
	}

	tampil := AbsensiTampilData{
		Name:         siswa.Nama,
		Nis:          siswa.Nis,
		NamaKelas:    kelas.NamaKelas,
		Jurusan:      kelas.Jurusan,
		ImageProfile: siswa.ImageProfile,
		Jenis:        jenis,
		Jam:          jamSekarang,
		Status:       "HADIR",
	}

	// =====================================================
	// ABSEN PULANG
	// =====================================================
	if jenis == "pulang" {

		if !ada {
			tolakAbsensi(c, http.StatusNotFound, "Siswa belum absen masuk hari ini")
			return
		}
		if existing.JamMasuk == nil {
			tolakAbsensi(c, http.StatusBadRequest, "Siswa tidak tercatat hadir hari ini, tidak bisa absen pulang")
			return
		}
		if existing.JamKeluar != nil {
			tolakAbsensi(c, http.StatusConflict, "Siswa sudah absen pulang pukul "+potongJam(existing.JamKeluar))
			return
		}

		if err := config.DB.Model(&models.AbsensiSiswa{}).
			Where("id = ?", existing.ID).
			Update("jam_keluar", jamSekarang).Error; err != nil {

			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Gagal menyimpan absensi pulang",
				"error":   err.Error(),
			})
			return
		}

		tampil.JamMasuk = potongJam(existing.JamMasuk)
		tampil.JamPulang = jamSekarang[:5]

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Absensi pulang berhasil disimpan",
			"data":    tampil,
		})
		return
	}

	// =====================================================
	// ABSEN MASUK
	// =====================================================
	if ada {
		if existing.JamMasuk != nil {
			tolakAbsensi(c, http.StatusConflict, "Siswa sudah absen masuk pukul "+potongJam(existing.JamMasuk))
		} else {
			tolakAbsensi(c, http.StatusConflict, "Siswa sudah tercatat tidak hadir (ALPA/izin/sakit) pada tanggal ini")
		}
		return
	}

	// Absen masuk setelah jam masuk sekolah berstatus Terlambat (kode T).
	kodeStatus := "H"
	menitTerlambat := 0
	batas := services.JamMasukSekolah(config.DB)
	if jamSekarang[:5] > batas {
		kodeStatus = "T"
		jamBatas, _ := strconv.Atoi(batas[:2])
		menitBatas, _ := strconv.Atoi(batas[3:5])
		menitTerlambat = (now.Hour()*60 + now.Minute()) - (jamBatas*60 + menitBatas)
	}

	var hadir models.StatusKehadiran
	if err := config.DB.Where("kode = ?", kodeStatus).First(&hadir).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Status kehadiran kode " + kodeStatus + " tidak ditemukan. Jalankan migration terbaru.",
		})
		return
	}

	data := models.AbsensiSiswa{
		SiswaKelasID:      siswaKelas.ID,
		SemesterID:        semester.Id,
		StatusKehadiranID: hadir.ID,
		Tanggal:           tanggalDB,
		Keterangan:        request.Keterangan,
		JamMasuk:          &jamSekarang,
		JamKeluar:         nil,
	}

	if err := config.DB.Create(&data).Error; err != nil {

		// Duplicate entry dari unique index
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			tolakAbsensi(c, http.StatusConflict, "Siswa sudah melakukan absensi pada tanggal ini")
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menyimpan absensi",
			"error":   err.Error(),
		})
		return
	}

	tampil.JamMasuk = jamSekarang[:5]

	pesan := "Absensi masuk berhasil disimpan"
	if kodeStatus == "T" {
		tampil.Status = "TERLAMBAT"
		tampil.Terlambat = true
		tampil.MenitTerlambat = menitTerlambat
		pesan = "Absensi masuk berhasil disimpan (terlambat " + strconv.Itoa(menitTerlambat) + " menit)"
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": pesan,
		"data":    tampil,
	})
}
