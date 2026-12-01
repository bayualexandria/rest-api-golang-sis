package utils

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

// ErrGoogleNotConfigured dikembalikan bila GOOGLE_CLIENT_ID belum diisi di .env.
var ErrGoogleNotConfigured = errors.New("GOOGLE_CLIENT_ID belum dikonfigurasi di file .env")

// GoogleClaims adalah isi ID token Google yang sudah diverifikasi.
type GoogleClaims struct {
	Iss           string `json:"iss"`
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Exp           string `json:"exp"`
}

// VerifyGoogleIDToken memverifikasi ID token Google ke server Google (tokeninfo),
// lalu memeriksa audience (client id kita), issuer, status verifikasi email, dan masa berlaku.
// Identitas (email, sub, nama) HANYA boleh diambil dari hasil fungsi ini,
// tidak pernah dari input yang dikirim klien.
func VerifyGoogleIDToken(idToken string) (*GoogleClaims, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" {
		return nil, ErrGoogleNotConfigured
	}
	if idToken == "" {
		return nil, errors.New("token Google kosong")
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(idToken))
	if err != nil {
		return nil, errors.New("gagal menghubungi server Google")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("token Google tidak valid")
	}

	var claims GoogleClaims
	if err := json.NewDecoder(resp.Body).Decode(&claims); err != nil {
		return nil, errors.New("respons Google tidak dapat dibaca")
	}

	if claims.Aud != clientID {
		return nil, errors.New("token Google bukan untuk aplikasi ini")
	}
	if claims.Iss != "accounts.google.com" && claims.Iss != "https://accounts.google.com" {
		return nil, errors.New("penerbit token Google tidak valid")
	}
	if claims.EmailVerified != "true" {
		return nil, errors.New("email Google belum terverifikasi")
	}

	exp, err := strconv.ParseInt(claims.Exp, 10, 64)
	if err != nil || time.Now().Unix() >= exp {
		return nil, errors.New("token Google sudah kedaluwarsa")
	}
	if claims.Email == "" || claims.Sub == "" {
		return nil, errors.New("data akun Google tidak lengkap")
	}

	return &claims, nil
}
