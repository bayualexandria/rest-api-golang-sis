package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAccessToken menghapus (mencabut) access token milik user yang sedang login.
// Endpoint ini wajib lewat AuthMiddleware dan hanya boleh mencabut token miliknya sendiri.
// Isi token tidak pernah dikembalikan ke klien.
func GetAccessToken(c *gin.Context) {
	userData, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized!", "status": 401})
		return
	}

	user := userData.(models.User)
	username := c.Param("username")

	if user.Username != username {
		c.JSON(http.StatusForbidden, gin.H{"message": "Tidak boleh mencabut token milik user lain!", "status": 403})
		return
	}

	config.DB.Where("tokenable_id = ?", username).Delete(&models.PersonalAccessToken{})

	// Hapus cookie di browser
	c.SetCookie("access_token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "Access token berhasil dihapus", "status": 200})
}
