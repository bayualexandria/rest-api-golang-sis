package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func LoginUserAdminSocialMedia(c *gin.Context) {
	var user models.User
	// Identitas diambil dari ID token Google yang diverifikasi server, bukan dari URL.
	email, idGoogle, nameGoogle, ok := verifiedGoogleIdentity(c)
	if !ok {
		return
	}
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		catatAuditLogin(c, email, "admin", false, "Google: Email belum terdaftar")
		c.JSON(403, gin.H{"message": "User belum terdaftar! Silahkan hubungi administrator sekolah.", "status": 403})
		return
	} else {

		if user.StatusId != 1 && user.StatusId != 2 && user.StatusId != 3 {
			catatAuditLogin(c, user.Username, "admin", false, "Google: Tidak memiliki akses login")
			c.JSON(403, gin.H{"message": "User ini bukan guru atau admin! Silahkan hubungi administrator sekolah.", "status": 403})
			return
		} else {

			if user.EmailVerifiedAt == "" {
				catatAuditLogin(c, user.Username, "admin", false, "Google: Email belum terverifikasi")
				c.JSON(403, gin.H{"message": "Email belum terverifikasi! Silahkan verifikasi email terlebih dahulu.", "status": 403})
				return
			} else {
				var linkedSocialAccount models.LinkedSocialMediaAccount
				token, err := utils.GenerateJWT(user.Username)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat token"})
					return
				}
				var inputToken models.PersonalAccessToken
				inputToken.Token = token
				inputToken.TokenableType = "User"
				inputToken.TokenableID = user.Username
				inputToken.Name = "Personal Access Token"
				inputToken.Abilities = "*"

				if err := config.DB.Where("provider_id = ?", idGoogle).First(&linkedSocialAccount).Error; err != nil {
					linkedSocialAccount.UserID = user.Username
					linkedSocialAccount.ProviderName = nameGoogle
					linkedSocialAccount.ProviderID = idGoogle
					config.DB.Create(&linkedSocialAccount)
					config.DB.Create(&inputToken)
					// Di dalam controller saat LOGIN BERHASIL:
					// Gunakan properti cookie standar go untuk mengatur SameSite secara eksplisit
					c.Writer.Header().Set("Set-Cookie", "access_token="+token+"; Max-Age=86400; Path=/; SameSite=Lax; HttpOnly")

					// ATAU jika menggunakan c.SetCookie bawaan Gin, pastikan parameternya seperti ini:
					// c.SetCookie("access_token", token, 86400, "/", "", false, true)
					catatAuditLogin(c, user.Username, "admin", true, "Google: Login berhasil")
					c.JSON(200, gin.H{"message": "Login berhasil!", "status": 200, "user": user})
					return
				} else {
					linkedSocialAccount.ProviderName = nameGoogle
					linkedSocialAccount.ProviderID = idGoogle
					config.DB.Save(&linkedSocialAccount)
					config.DB.Create(&inputToken)
					// Di dalam controller saat LOGIN BERHASIL:
					// Gunakan properti cookie standar go untuk mengatur SameSite secara eksplisit
					c.Writer.Header().Set("Set-Cookie", "access_token="+token+"; Max-Age=86400; Path=/; SameSite=Lax; HttpOnly")

					// ATAU jika menggunakan c.SetCookie bawaan Gin, pastikan parameternya seperti ini:
					// c.SetCookie("access_token", token, 86400, "/", "", false, true)
					catatAuditLogin(c, user.Username, "admin", true, "Google: Login berhasil")
					c.JSON(200, gin.H{"message": "Login berhasil!", "status": 200, "user": user})
					return
				}
			}
		}

	}

}

func LoginUserSiswaSocialMedia(c *gin.Context) {
	var user models.User
	// Identitas diambil dari ID token Google yang diverifikasi server, bukan dari URL.
	email, idGoogle, nameGoogle, ok := verifiedGoogleIdentity(c)
	if !ok {
		return
	}
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		catatAuditLogin(c, email, "siswa", false, "Google: Email belum terdaftar")
		c.JSON(403, gin.H{"message": "User belum terdaftar! Silahkan hubungi administrator sekolah.", "status": 403})
		return
	} else {

		if user.StatusId != 4 {
			catatAuditLogin(c, user.Username, "siswa", false, "Google: Tidak memiliki akses login")
			c.JSON(403, gin.H{"message": "User ini bukan siswa! Silahkan hubungi administrator sekolah.", "status": 403})
			return
		} else {

			if user.EmailVerifiedAt == "" {
				catatAuditLogin(c, user.Username, "siswa", false, "Google: Email belum terverifikasi")
				c.JSON(403, gin.H{"message": "Email belum terverifikasi! Silahkan verifikasi email terlebih dahulu.", "status": 403})
				return
			} else {

				var siswa models.Siswa
				if err := config.DB.Table("siswa").Where("nis = ?", user.Username).First(&siswa).Error; err != nil {
					catatAuditLogin(c, user.Username, "siswa", false, "Google: Data siswa tidak ditemukan")
					c.JSON(403, gin.H{"message": "Data siswa tidak ada!", "status": 403})
					return
				}

				var siswaKelas models.SiswaKelas
				if err := config.DB.Table("siswa_kelas").Where("siswa_id = ?", siswa.Id).First(&siswaKelas).Error; err != nil {
					catatAuditLogin(c, user.Username, "siswa", false, "Google: Siswa belum terdaftar dalam kelas")
					c.JSON(403, gin.H{"message": "Siswa belum terdaftar dalam kelas!", "status": 403})
					return
				}
				var linkedSocialAccount models.LinkedSocialMediaAccount
				token, err := utils.GenerateJWT(user.Username)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat token"})
					return
				}
				var inputToken models.PersonalAccessToken
				inputToken.Token = token
				inputToken.TokenableType = "User"
				inputToken.TokenableID = user.Username
				inputToken.Name = "Personal Access Token"
				inputToken.Abilities = "*"

				if err := config.DB.Where("provider_id = ?", idGoogle).First(&linkedSocialAccount).Error; err != nil {
					linkedSocialAccount.UserID = user.Username
					linkedSocialAccount.ProviderName = nameGoogle
					linkedSocialAccount.ProviderID = idGoogle
					config.DB.Create(&linkedSocialAccount)
					config.DB.Create(&inputToken)
					// Di dalam controller saat LOGIN BERHASIL:
					// Gunakan properti cookie standar go untuk mengatur SameSite secara eksplisit
					c.Writer.Header().Set("Set-Cookie", "access_token="+token+"; Max-Age=86400; Path=/; SameSite=Lax; HttpOnly")

					// ATAU jika menggunakan c.SetCookie bawaan Gin, pastikan parameternya seperti ini:
					// c.SetCookie("access_token", token, 86400, "/", "", false, true)
					catatAuditLogin(c, user.Username, "siswa", true, "Google: Login berhasil")
					c.JSON(200, gin.H{"message": "Login berhasil!", "status": 200, "user": user})
					return
				} else {
					linkedSocialAccount.ProviderName = nameGoogle
					linkedSocialAccount.ProviderID = idGoogle
					config.DB.Save(&linkedSocialAccount)
					config.DB.Create(&inputToken)
					// Di dalam controller saat LOGIN BERHASIL:
					// Gunakan properti cookie standar go untuk mengatur SameSite secara eksplisit
					c.Writer.Header().Set("Set-Cookie", "access_token="+token+"; Max-Age=86400; Path=/; SameSite=Lax; HttpOnly")

					// ATAU jika menggunakan c.SetCookie bawaan Gin, pastikan parameternya seperti ini:
					// c.SetCookie("access_token", token, 86400, "/", "", false, true)
					catatAuditLogin(c, user.Username, "siswa", true, "Google: Login berhasil")
					c.JSON(200, gin.H{"message": "Login berhasil!", "status": 200, "user": user})
					return
				}
			}
		}

	}

}

// Implementation for social media login goes here
