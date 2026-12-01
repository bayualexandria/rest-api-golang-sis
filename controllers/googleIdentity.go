package controllers

import (
	"backend-api/utils"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// verifiedGoogleIdentity membaca ID token Google dari body JSON ({"credential": "..."}),
// memverifikasinya, lalu mengembalikan email, id (sub), dan nama yang sah.
// Jika gagal, respons error sudah dikirim dan ok bernilai false.
func verifiedGoogleIdentity(c *gin.Context) (email, id, name string, ok bool) {
	var req struct {
		Credential string `json:"credential" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Credential Google wajib dikirim", "status": 400})
		return "", "", "", false
	}

	claims, err := utils.VerifyGoogleIDToken(req.Credential)
	if err != nil {
		if errors.Is(err, utils.ErrGoogleNotConfigured) {
			log.Println("Login Google gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Login Google belum dikonfigurasi pada server", "status": 500})
			return "", "", "", false
		}
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Verifikasi akun Google gagal", "status": 401})
		return "", "", "", false
	}

	return claims.Email, claims.Sub, claims.Name, true
}
