package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Pengaturan absensi: jam masuk sekolah (batas terlambat)
//
//   GET /api/absensi/pengaturan   (admin, wali kelas, guru)
//   PUT /api/absensi/pengaturan   (admin)   { "jam_masuk": "07:00" }
// =====================================================================

func GetPengaturanAbsensi(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mendapatkan pengaturan absensi",
		"data":    gin.H{"jam_masuk": services.JamMasukSekolah(config.DB)},
		"status":  200,
	})
}

func UpdatePengaturanAbsensi(c *gin.Context) {
	var req struct {
		JamMasuk string `json:"jam_masuk"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !polaJam.MatchString(req.JamMasuk) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Jam masuk harus berformat HH:MM", "status": 400})
		return
	}

	data := map[string]interface{}{"jam_masuk": req.JamMasuk, "updated_at": time.Now()}

	var jumlah int64
	config.DB.Model(&models.PengaturanAbsensi{}).Where("id = ?", 1).Count(&jumlah)
	var err error
	if jumlah == 0 {
		data["id"] = 1
		err = config.DB.Model(&models.PengaturanAbsensi{}).Create(data).Error
	} else {
		err = config.DB.Model(&models.PengaturanAbsensi{}).Where("id = ?", 1).Updates(data).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan pengaturan absensi", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Jam masuk sekolah berhasil disimpan",
		"data":    gin.H{"jam_masuk": req.JamMasuk},
		"status":  200,
	})
}
