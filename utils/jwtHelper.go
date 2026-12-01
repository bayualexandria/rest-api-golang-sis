package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Secret dibaca saat dipakai, bukan saat inisialisasi paket, karena file .env
// baru dimuat di main() (godotenv.Load). Membacanya di level paket membuat secret kosong.
func jwtSecret() []byte {
	return []byte(os.Getenv("JWT_SECRET"))
}

func GenerateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret())
}

// VerifyJWT memeriksa tanda tangan (hanya HS256) dan masa berlaku token.
func VerifyJWT(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret(), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
}
