package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Konten website (berita, fasilitas, prestasi)
//
//   GET    /api/public/konten?tipe=berita   publik, tanpa login
//   POST   /api/konten/                     admin
//   PUT    /api/konten/:id                  admin
//   DELETE /api/konten/:id                  admin
// =====================================================================

var tipeKontenSah = map[string]bool{"berita": true, "fasilitas": true, "prestasi": true}

type kontenRequest struct {
	Tipe         string `json:"tipe" binding:"required"`
	Judul        string `json:"judul" binding:"required"`
	Kategori     string `json:"kategori"`
	Ikon         string `json:"ikon"`
	Ringkasan    string `json:"ringkasan"`
	Isi          string `json:"isi"`
	Penulis      string `json:"penulis"`
	Tanggal      string `json:"tanggal"`
	Unggulan     bool   `json:"unggulan"`
	DataTambahan string `json:"data_tambahan"`
}

// terapkanKonten memvalidasi request lalu mengisi model. Mengembalikan pesan error (kosong bila sah).
func terapkanKonten(req kontenRequest, konten *models.KontenWebsite) string {
	if !tipeKontenSah[req.Tipe] {
		return "Tipe konten harus berita, fasilitas, atau prestasi"
	}
	if utf8.RuneCountInString(req.Judul) > 255 {
		return "Judul maksimal 255 karakter"
	}
	if utf8.RuneCountInString(req.Kategori) > 50 || utf8.RuneCountInString(req.Ikon) > 20 || utf8.RuneCountInString(req.Penulis) > 100 {
		return "Kategori, ikon, atau penulis terlalu panjang"
	}
	if utf8.RuneCountInString(req.Isi) > 20000 || utf8.RuneCountInString(req.Ringkasan) > 2000 || utf8.RuneCountInString(req.DataTambahan) > 5000 {
		return "Isi, ringkasan, atau data tambahan terlalu panjang"
	}
	if req.DataTambahan != "" && !json.Valid([]byte(req.DataTambahan)) {
		return "Data tambahan harus berupa JSON yang valid"
	}

	var tanggal *time.Time
	if req.Tanggal != "" {
		t, err := time.ParseInLocation("2006-01-02", req.Tanggal, time.Now().Location())
		if err != nil {
			return "Format tanggal harus YYYY-MM-DD"
		}
		tanggal = &t
	}

	konten.Tipe = req.Tipe
	konten.Judul = req.Judul
	konten.Kategori = req.Kategori
	konten.Ikon = req.Ikon
	konten.Ringkasan = req.Ringkasan
	konten.Isi = req.Isi
	konten.Penulis = req.Penulis
	konten.Tanggal = tanggal
	konten.Unggulan = req.Unggulan
	konten.DataTambahan = req.DataTambahan
	return ""
}

func GetKontenPublik(c *gin.Context) {
	tipe := c.Query("tipe")
	if !tipeKontenSah[tipe] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Parameter tipe harus berita, fasilitas, atau prestasi", "status": 400})
		return
	}

	data := []models.KontenWebsite{}
	if err := config.DB.Where("tipe = ?", tipe).
		Order("unggulan DESC, tanggal DESC, id DESC").
		Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil konten", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Konten berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

func AddKonten(c *gin.Context) {
	var req kontenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tipe dan judul wajib diisi", "status": 400})
		return
	}

	var konten models.KontenWebsite
	if pesan := terapkanKonten(req, &konten); pesan != "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": pesan, "status": 400})
		return
	}

	if err := config.DB.Create(&konten).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan konten", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Konten berhasil ditambahkan", "data": konten, "status": 201})
}

func UpdateKonten(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "ID konten tidak valid", "status": 400})
		return
	}

	var konten models.KontenWebsite
	if err := config.DB.Where("id = ?", id).First(&konten).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Konten tidak ditemukan", "status": 404})
		return
	}

	var req kontenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tipe dan judul wajib diisi", "status": 400})
		return
	}

	if pesan := terapkanKonten(req, &konten); pesan != "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": pesan, "status": 400})
		return
	}

	// Save agar tanggal kosong (NULL) juga ikut tersimpan
	if err := config.DB.Save(&konten).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memperbarui konten", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Konten berhasil diperbarui", "data": konten, "status": 200})
}

func DeleteKonten(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "ID konten tidak valid", "status": 400})
		return
	}

	result := config.DB.Where("id = ?", id).Delete(&models.KontenWebsite{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus konten", "status": 500})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Konten tidak ditemukan", "status": 404})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Konten berhasil dihapus", "status": 200})
}
