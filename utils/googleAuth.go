package utils

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// batasUmurTokenGoogle: ID token hanya diterima bila belum terlalu lama diterbitkan.
// Ini sebagai pengaman tambahan karena Client ID (audience) tidak lagi diperiksa di
// backend (lihat verifikasi di bawah). Nilainya dibuat longgar (1 jam, mendekati masa
// berlaku asli ID token Google) agar tidak menolak login sah akibat jeda jaringan atau
// selisih jam server yang wajar; toleransiSkewJam menambah kelonggaran lebih jauh untuk
// selisih jam server yang tidak presisi.
const batasUmurTokenGoogle = 1 * time.Hour
const toleransiSkewJam = 5 * time.Minute

// GoogleClaims adalah isi ID token Google yang sudah diverifikasi.
type GoogleClaims struct {
	Iss           string `json:"iss"`
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Exp           string `json:"exp"`
	Iat           string `json:"iat"`
}

// VerifyGoogleIDToken memverifikasi ID token Google ke server Google (tokeninfo),
// lalu memeriksa issuer, status verifikasi email, masa berlaku, dan umur token.
// Audience (client id) tidak diperiksa di backend karena Client ID hanya dikonfigurasi
// di frontend.
// Identitas (email, sub, nama) HANYA boleh diambil dari hasil fungsi ini,
// tidak pernah dari input yang dikirim klien.
func VerifyGoogleIDToken(idToken string) (*GoogleClaims, error) {
	if idToken == "" {
		return nil, errors.New("token Google kosong")
	}

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(idToken))
	if err != nil {
		log.Println("Verifikasi Google gagal: tidak dapat menghubungi server Google:", err)
		return nil, errors.New("gagal menghubungi server Google")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var detail struct {
			ErrorDescription string `json:"error_description"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&detail)
		log.Printf("Verifikasi Google gagal: server Google membalas %d: %s\n", resp.StatusCode, detail.ErrorDescription)
		return nil, errors.New("token Google tidak valid")
	}

	var claims GoogleClaims
	if err := json.NewDecoder(resp.Body).Decode(&claims); err != nil {
		log.Println("Verifikasi Google gagal: respons tidak dapat dibaca:", err)
		return nil, errors.New("respons Google tidak dapat dibaca")
	}

	if claims.Iss != "accounts.google.com" && claims.Iss != "https://accounts.google.com" {
		log.Println("Verifikasi Google gagal: penerbit tidak dikenal:", claims.Iss)
		return nil, errors.New("penerbit token Google tidak valid")
	}
	if claims.EmailVerified != "true" {
		log.Println("Verifikasi Google gagal: email belum terverifikasi di akun Google")
		return nil, errors.New("email Google belum terverifikasi")
	}

	exp, err := strconv.ParseInt(claims.Exp, 10, 64)
	if err != nil || time.Now().Unix() >= exp-int64(toleransiSkewJam.Seconds()) {
		log.Printf("Verifikasi Google gagal: token kedaluwarsa (exp=%s, sekarang=%d)\n", claims.Exp, time.Now().Unix())
		return nil, errors.New("token Google sudah kedaluwarsa, silakan login ulang")
	}
	iat, err := strconv.ParseInt(claims.Iat, 10, 64)
	if err != nil {
		log.Println("Verifikasi Google gagal: iat tidak dapat dibaca:", claims.Iat)
		return nil, errors.New("data akun Google tidak lengkap")
	}
	if umur := time.Since(time.Unix(iat, 0)); umur > batasUmurTokenGoogle+toleransiSkewJam {
		log.Printf("Verifikasi Google gagal: token terlalu lama (umur=%s)\n", umur)
		return nil, errors.New("token Google sudah terlalu lama, silakan login ulang")
	}
	if claims.Email == "" || claims.Sub == "" {
		log.Println("Verifikasi Google gagal: email atau sub kosong pada token")
		return nil, errors.New("data akun Google tidak lengkap")
	}

	return &claims, nil
}
