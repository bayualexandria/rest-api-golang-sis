package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Hari libur (tidak ada absensi selain hari Minggu)
//
//   GET    /api/hari-libur?tahun=2026       (admin, wali kelas, guru)
//   POST   /api/hari-libur                  (admin)
//   DELETE /api/hari-libur/:id              (admin)
//   GET    /api/absensi/status-hari?tanggal=YYYY-MM-DD   (default: hari ini)
// =====================================================================

var jenisHariLibur = map[string]bool{
	"nasional":     true,
	"cuti_bersama": true,
	"libur_sekolah": true,
}

func GetHariLibur(c *gin.Context) {
	tahun, err := strconv.Atoi(c.DefaultQuery("tahun", strconv.Itoa(time.Now().Year())))
	if err != nil || tahun < 2000 || tahun > 2100 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter tahun tidak valid", "status": 400})
		return
	}

	awal := time.Date(tahun, time.January, 1, 0, 0, 0, 0, time.Local)
	akhir := time.Date(tahun, time.December, 31, 0, 0, 0, 0, time.Local)

	var data []models.HariLibur
	if err := config.DB.
		Where("tanggal >= ? AND tanggal <= ?", awal, akhir).
		Order("tanggal ASC").
		Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat hari libur", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mendapatkan hari libur",
		"data":    data,
		"tahun":   tahun,
		"status":  200,
	})
}

type hariLiburRequest struct {
	Tanggal    string `json:"tanggal" binding:"required"`
	Keterangan string `json:"keterangan" binding:"required"`
	Jenis      string `json:"jenis"`
}

func AddHariLibur(c *gin.Context) {
	var req hariLiburRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Tanggal dan keterangan wajib diisi", "status": 400})
		return
	}

	t, err := time.ParseInLocation("2006-01-02", req.Tanggal, time.Local)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Tanggal harus berformat YYYY-MM-DD", "status": 400})
		return
	}

	keterangan := strings.TrimSpace(req.Keterangan)
	if keterangan == "" || len(keterangan) > 150 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Keterangan wajib diisi (maksimal 150 karakter)", "status": 400})
		return
	}

	jenis := req.Jenis
	if jenis == "" {
		jenis = "libur_sekolah"
	}
	if !jenisHariLibur[jenis] {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Jenis harus nasional, cuti_bersama, atau libur_sekolah", "status": 400})
		return
	}

	var jumlah int64
	config.DB.Model(&models.HariLibur{}).Where("tanggal = ?", t).Count(&jumlah)
	if jumlah > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Tanggal tersebut sudah terdaftar sebagai hari libur", "status": 409})
		return
	}

	libur := models.HariLibur{Tanggal: t, Keterangan: keterangan, Jenis: jenis}
	if err := config.DB.Create(&libur).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan hari libur", "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Hari libur berhasil ditambahkan", "data": libur, "status": 201})
}

func DeleteHariLibur(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID tidak valid", "status": 400})
		return
	}

	hasil := config.DB.Where("id = ?", id).Delete(&models.HariLibur{})
	if hasil.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus hari libur", "status": 500})
		return
	}
	if hasil.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Hari libur tidak ditemukan", "status": 404})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Hari libur berhasil dihapus", "status": 200})
}

// GetStatusHariAbsensi memberi tahu apakah suatu tanggal ada absensinya.
func GetStatusHariAbsensi(c *gin.Context) {
	var tanggal time.Time
	if raw := c.Query("tanggal"); raw != "" {
		t, err := time.ParseInLocation("2006-01-02", raw, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Tanggal harus berformat YYYY-MM-DD", "status": 400})
			return
		}
		tanggal = t
	} else {
		tanggal = services.TanggalSekolah(time.Now())
	}

	libur, alasan, err := services.CekHariLibur(config.DB, tanggal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa hari libur", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tanggal":     tanggal.Format("2006-01-02"),
		"ada_absensi": !libur,
		"alasan":      alasan,
		"status":      200,
	})
}
