package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/notifications"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Hasil tes seleksi / wawancara (tatap muka)
//
//   PATCH /api/siswa-ppdb/kelulusan/:username   (admin)
//   body: { "status_kelulusan": "Proses" | "Lulus" | "Tidak_lulus" }
//
// Alur PPDB:
//   1. status_verifikasi  : verifikasi berkas, data diri, dan data orang tua
//   2. status_kelulusan   : "Proses" setelah Diverifikasi (menunggu tes tatap muka)
//   3. "Lulus"            : data PPDB dipindahkan menjadi data siswa (NIS + akun)
//      "Tidak_lulus"      : alur pendaftaran berhenti di tahap Tes Seleksi / Wawancara
// =====================================================================

type kelulusanRequest struct {
	StatusKelulusan string `json:"status_kelulusan" form:"status_kelulusan" binding:"required,oneof=Proses Lulus Tidak_lulus"`
}

func UpdateKelulusanPPDB(c *gin.Context) {
	username := c.Param("username")

	var req kelulusanRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"message": "Status kelulusan harus Proses, Lulus, atau Tidak_lulus", "status": 400})
		return
	}

	var pendaftaran models.Pendaftaran
	if err := config.DB.Where("nomor_pendaftaran = ?", username).First(&pendaftaran).Error; err != nil {
		c.JSON(404, gin.H{"message": "Data pendaftaran tidak ditemukan", "status": 404})
		return
	}

	if pendaftaran.StatusVerifikasi != "Diverifikasi" {
		c.JSON(409, gin.H{"message": "Berkas harus berstatus Diverifikasi sebelum hasil tes ditetapkan", "status": 409})
		return
	}
	if pendaftaran.NisSiswa != nil {
		c.JSON(409, gin.H{
			"message": "Calon siswa ini sudah lulus dan menjadi siswa (NIS " + strconv.FormatUint(*pendaftaran.NisSiswa, 10) + "), hasil tes tidak bisa diubah lagi",
			"status":  409,
		})
		return
	}

	// Belum lulus / tidak lulus: cukup simpan status.
	if req.StatusKelulusan != "Lulus" {
		if err := config.DB.Model(&models.Pendaftaran{}).
			Where("nomor_pendaftaran = ?", username).
			Update("status_kelulusan", req.StatusKelulusan).Error; err != nil {
			c.JSON(500, gin.H{"message": "Gagal menyimpan hasil tes", "error": err.Error(), "status": 500})
			return
		}
		c.JSON(200, gin.H{"success": true, "message": "Hasil tes berhasil disimpan", "status": 200})
		return
	}

	// Lulus: pindahkan data PPDB menjadi data siswa (sekali saja).
	var hasil hasilPindahSiswa
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		h, err := pindahkanKeDataSiswa(tx, username)
		if err != nil {
			return err
		}
		hasil = h
		if err := tx.Model(&models.Pendaftaran{}).Where("nomor_pendaftaran = ?", username).Updates(map[string]interface{}{
			"status_kelulusan": "Lulus",
			"nis_siswa":        hasil.Nis,
		}).Error; err != nil {
			return err
		}
		// Data PPDB yang sudah lulus diarsipkan (soft delete).
		return arsipkanDataPPDB(tx, username)
	})
	if err != nil {
		var pesan errPPDB
		if errors.As(err, &pesan) {
			c.JSON(409, gin.H{"message": pesan.Error(), "status": 409})
			return
		}
		c.JSON(500, gin.H{
			"message": "Gagal memindahkan data calon siswa menjadi data siswa",
			"error":   err.Error(),
			"status":  500,
		})
		return
	}

	nisStr := strconv.FormatUint(hasil.Nis, 10)
	go func() {
		_ = notifications.NotifikasiPPDBDiterima(hasil.Email, hasil.Nama, nisStr)
	}()

	c.JSON(200, gin.H{
		"success": true,
		"message": "Calon siswa dinyatakan lulus. Data dipindahkan ke data siswa dengan NIS " + nisStr + " dan data PPDB diarsipkan (soft delete)",
		"nis":     hasil.Nis,
		"status":  200,
	})
}
