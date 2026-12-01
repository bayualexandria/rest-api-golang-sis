package controllers

import (
	"backend-api/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GuruPublic hanya memuat data yang aman ditampilkan di website publik.
// Tidak ada NIP, email, no HP, alamat, atau tanggal lahir.
type GuruPublic struct {
	Id           uint64 `json:"id"`
	Name         string `json:"name"`
	StatusGuru   string `json:"status_guru"`
	ImageProfile string `json:"image_profile"`
}

// GetGuruPublic dipakai halaman publik (Tenaga Pengajar dan beranda).
func GetGuruPublic(c *gin.Context) {
	guru := []GuruPublic{}

	err := config.DB.
		Table("users").
		Joins("JOIN guru ON users.username = guru.nip").
		Joins("JOIN status_guru ON guru.status_guru_id = status_guru.id").
		Select(`
			guru.id,
			users.name,
			guru.image_profile,
			status_guru.nama_status AS status_guru
		`).
		Where("users.deleted_at IS NULL").
		Scan(&guru).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data guru",
			"status":  500,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data guru berhasil ditampilkan!",
		"data":    guru,
		"total":   len(guru),
	})
}
