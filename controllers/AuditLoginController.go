package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Audit login
//
//   GET /api/audit-login?page=1&limit=20&tipe=admin&status=gagal&q=username
//       &dari=2026-12-01&sampai=2026-12-31      (khusus admin)
// =====================================================================

func potongTeks(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// catatAuditLogin menyimpan satu baris audit. Kegagalan menyimpan audit
// tidak boleh menggagalkan proses login, jadi error hanya diabaikan.
func catatAuditLogin(c *gin.Context, username, tipe string, berhasil bool, keterangan string) {
	status := "gagal"
	if berhasil {
		status = "berhasil"
	}
	audit := models.AuditLogin{
		Username:   potongTeks(username, 100),
		Tipe:       tipe,
		Status:     status,
		Keterangan: potongTeks(keterangan, 255),
		IpAddress:  potongTeks(c.ClientIP(), 64),
		UserAgent:  potongTeks(c.Request.UserAgent(), 255),
		CreatedAt:  time.Now(),
	}
	config.DB.Create(&audit)
}

func GetAuditLogin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := config.DB.Model(&models.AuditLogin{})

	if tipe := c.Query("tipe"); tipe == "admin" || tipe == "siswa" || tipe == "ppdb" {
		query = query.Where("tipe = ?", tipe)
	}
	if status := c.Query("status"); status == "berhasil" || status == "gagal" {
		query = query.Where("status = ?", status)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		query = query.Where("username LIKE ?", "%"+q+"%")
	}
	if dari := c.Query("dari"); dari != "" {
		t, err := time.ParseInLocation("2006-01-02", dari, time.Now().Location())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Format tanggal dari harus YYYY-MM-DD", "status": 400})
			return
		}
		query = query.Where("created_at >= ?", t)
	}
	if sampai := c.Query("sampai"); sampai != "" {
		t, err := time.ParseInLocation("2006-01-02", sampai, time.Now().Location())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Format tanggal sampai harus YYYY-MM-DD", "status": 400})
			return
		}
		query = query.Where("created_at < ?", t.AddDate(0, 0, 1))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat audit login", "status": 500})
		return
	}

	var data []models.AuditLogin
	if err := query.Order("created_at DESC, id DESC").Limit(limit).Offset((page - 1) * limit).Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat audit login", "status": 500})
		return
	}

	var gagal24Jam int64
	config.DB.Model(&models.AuditLogin{}).
		Where("status = ? AND created_at >= ?", "gagal", time.Now().Add(-24*time.Hour)).
		Count(&gagal24Jam)

	c.JSON(http.StatusOK, gin.H{
		"data":          data,
		"total":         total,
		"page":          page,
		"limit":         limit,
		"gagal_24_jam":  gagal24Jam,
		"status":        200,
	})
}
