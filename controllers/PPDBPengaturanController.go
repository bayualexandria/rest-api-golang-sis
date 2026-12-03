package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/notifications"
	"backend-api/utils"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Pengaturan jadwal PPDB, lapor diri, dan lupa sandi calon siswa
//
//   GET  /api/ppdb/pengaturan                     (publik)
//   PUT  /api/siswa-ppdb/pengaturan               (admin)
//   POST /api/ppdb/lapor-diri                     (calon siswa)
//   POST /api/auth/ppdb/forgot-password           (publik)
//   GET  /api/auth/ppdb/send-reset-password/:email/:token
// =====================================================================

const formatTanggal = "2006-01-02"

var polaJam = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// pemilikPPDB memastikan sesi PPDB yang sedang login adalah pemilik username
// yang diminta. Bila bukan, respons 403 langsung dikirim dan false dikembalikan.
func pemilikPPDB(c *gin.Context, username string) bool {
	pemilik := ""
	if v, ok := c.Get("user"); ok {
		switch u := v.(type) {
		case models.UserCalonSiswa:
			pemilik = u.Username
		case *models.UserCalonSiswa:
			pemilik = u.Username
		}
	}
	if pemilik == "" || pemilik != username {
		c.JSON(http.StatusForbidden, gin.H{
			"message": "Anda tidak berhak mengakses data calon siswa lain",
			"status":  403,
		})
		return false
	}
	return true
}

func frontendURL() string {
	u := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")
	if u == "" {
		u = "https://sis.dev-coding.web.id"
	}
	return u
}

// ambilPengaturanPPDB mengembalikan pengaturan tersimpan, atau nilai awal
// (tahun ajaran berjalan, tanggal kosong) bila admin belum mengaturnya.
func ambilPengaturanPPDB() models.PengaturanPPDB {
	var p models.PengaturanPPDB
	if err := config.DB.Where("id = ?", 1).First(&p).Error; err != nil {
		tahun := time.Now().Year()
		return models.PengaturanPPDB{
			Id:          1,
			TahunAjaran: fmt.Sprintf("%d/%d", tahun, tahun+1),
		}
	}
	return p
}

// pendaftaranPPDBDibuka memeriksa jendela pendaftaran. Tanggal yang belum
// diatur dianggap tidak membatasi.
func pendaftaranPPDBDibuka() (bool, string) {
	p := ambilPengaturanPPDB()
	hariIni := time.Now().Format(formatTanggal)
	if p.PendaftaranMulai != "" && hariIni < p.PendaftaranMulai {
		return false, "Pendaftaran PPDB belum dibuka. Pendaftaran dimulai pada " + p.PendaftaranMulai
	}
	if p.PendaftaranSelesai != "" && hariIni > p.PendaftaranSelesai {
		return false, "Pendaftaran PPDB sudah ditutup pada " + p.PendaftaranSelesai
	}
	return true, ""
}

func GetPengaturanPPDB(c *gin.Context) {
	p := ambilPengaturanPPDB()
	dibuka, pesan := pendaftaranPPDBDibuka()
	c.JSON(http.StatusOK, gin.H{
		"message":         "Berhasil mendapatkan pengaturan PPDB",
		"status":          200,
		"data":            p,
		"pendaftaran_dibuka": dibuka,
		"pesan_pendaftaran":  pesan,
	})
}

type pengaturanPPDBRequest struct {
	TahunAjaran        string `json:"tahun_ajaran"`
	PendaftaranMulai   string `json:"pendaftaran_mulai"`
	PendaftaranSelesai string `json:"pendaftaran_selesai"`
	TanggalTes         string `json:"tanggal_tes"`
	JamTes             string `json:"jam_tes"`
	LokasiTes          string `json:"lokasi_tes"`
	TanggalPengumuman  string `json:"tanggal_pengumuman"`
	BatasLaporDiri     string `json:"batas_lapor_diri"`
}

func tanggalValid(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse(formatTanggal, s)
	return err == nil
}

func UpdatePengaturanPPDB(c *gin.Context) {
	var req pengaturanPPDBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message": "Format data tidak valid", "status": 400})
		return
	}

	req.TahunAjaran = strings.TrimSpace(req.TahunAjaran)
	req.LokasiTes = strings.TrimSpace(req.LokasiTes)

	for nama, nilai := range map[string]string{
		"Tanggal mulai pendaftaran":   req.PendaftaranMulai,
		"Tanggal selesai pendaftaran": req.PendaftaranSelesai,
		"Tanggal tes":                 req.TanggalTes,
		"Tanggal pengumuman":          req.TanggalPengumuman,
		"Batas lapor diri":            req.BatasLaporDiri,
	} {
		if !tanggalValid(nilai) {
			c.JSON(400, gin.H{"message": nama + " harus berformat YYYY-MM-DD", "status": 400})
			return
		}
	}
	if req.JamTes != "" && !polaJam.MatchString(req.JamTes) {
		c.JSON(400, gin.H{"message": "Jam tes harus berformat HH:MM", "status": 400})
		return
	}
	if req.TahunAjaran == "" || len(req.TahunAjaran) > 20 {
		c.JSON(400, gin.H{"message": "Tahun ajaran wajib diisi (contoh: 2026/2027)", "status": 400})
		return
	}
	if len(req.LokasiTes) > 255 {
		c.JSON(400, gin.H{"message": "Lokasi tes terlalu panjang", "status": 400})
		return
	}
	if req.PendaftaranMulai != "" && req.PendaftaranSelesai != "" && req.PendaftaranSelesai < req.PendaftaranMulai {
		c.JSON(400, gin.H{"message": "Tanggal selesai pendaftaran tidak boleh sebelum tanggal mulai", "status": 400})
		return
	}

	data := map[string]interface{}{
		"tahun_ajaran":        req.TahunAjaran,
		"pendaftaran_mulai":   req.PendaftaranMulai,
		"pendaftaran_selesai": req.PendaftaranSelesai,
		"tanggal_tes":         req.TanggalTes,
		"jam_tes":             req.JamTes,
		"lokasi_tes":          req.LokasiTes,
		"tanggal_pengumuman":  req.TanggalPengumuman,
		"batas_lapor_diri":    req.BatasLaporDiri,
		"updated_at":          time.Now(),
	}

	var jumlah int64
	config.DB.Model(&models.PengaturanPPDB{}).Where("id = ?", 1).Count(&jumlah)
	var err error
	if jumlah == 0 {
		data["id"] = 1
		err = config.DB.Model(&models.PengaturanPPDB{}).Create(data).Error
	} else {
		err = config.DB.Model(&models.PengaturanPPDB{}).Where("id = ?", 1).Updates(data).Error
	}
	if err != nil {
		c.JSON(500, gin.H{"message": "Gagal menyimpan pengaturan PPDB", "status": 500})
		return
	}

	c.JSON(200, gin.H{"message": "Pengaturan PPDB berhasil disimpan", "status": 200, "data": ambilPengaturanPPDB()})
}

// LaporDiriPPDB menyimpan konfirmasi lapor diri calon siswa yang sudah lolos.
func LaporDiriPPDB(c *gin.Context) {
	v, _ := c.Get("user")
	user, ok := v.(models.UserCalonSiswa)
	if !ok {
		c.JSON(401, gin.H{"message": "Sesi tidak valid", "status": 401})
		return
	}

	var pendaftaran models.Pendaftaran
	if err := config.DB.Where("nomor_pendaftaran = ?", user.Username).First(&pendaftaran).Error; err != nil {
		c.JSON(404, gin.H{"message": "Data pendaftaran tidak ditemukan", "status": 404})
		return
	}
	if pendaftaran.StatusKelulusan != "Lulus" {
		c.JSON(409, gin.H{"message": "Lapor diri hanya untuk calon siswa yang dinyatakan lulus tes seleksi", "status": 409})
		return
	}
	if pendaftaran.LaporDiriAt != nil {
		c.JSON(200, gin.H{"message": "Lapor diri sudah tercatat", "status": 200, "data": pendaftaran.LaporDiriAt})
		return
	}

	p := ambilPengaturanPPDB()
	if p.BatasLaporDiri != "" && time.Now().Format(formatTanggal) > p.BatasLaporDiri {
		c.JSON(403, gin.H{"message": "Batas lapor diri sudah berakhir pada " + p.BatasLaporDiri, "status": 403})
		return
	}

	sekarang := time.Now()
	if err := config.DB.Model(&models.Pendaftaran{}).
		Where("nomor_pendaftaran = ?", user.Username).
		Update("lapor_diri_at", sekarang).Error; err != nil {
		c.JSON(500, gin.H{"message": "Gagal menyimpan lapor diri", "status": 500})
		return
	}
	c.JSON(200, gin.H{"message": "Lapor diri berhasil dicatat", "status": 200, "data": sekarang})
}

// ForgotPasswordPPDB mengirim tautan reset ke email calon siswa. Responsnya
// selalu sama agar email yang terdaftar tidak bisa ditebak.
func ForgotPasswordPPDB(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message": "Masukkan alamat email yang valid", "status": 400})
		return
	}

	const pesan = "Jika email terdaftar, tautan reset sandi telah dikirim. Periksa kotak masuk atau folder spam."

	var user models.UserCalonSiswa
	if err := config.DB.Where("email = ?", strings.TrimSpace(req.Email)).First(&user).Error; err != nil {
		c.JSON(200, gin.H{"message": pesan, "status": 200})
		return
	}

	token, err := utils.GenerateJWT(user.Username)
	if err != nil {
		c.JSON(500, gin.H{"message": "Gagal membuat tautan reset", "status": 500})
		return
	}

	config.DB.Exec("DELETE FROM ppdb_password_reset_tokens WHERE email = ?", user.Email)
	if err := config.DB.Exec("INSERT INTO ppdb_password_reset_tokens (email, token, created_at) VALUES (?, ?, ?)", user.Email, token, time.Now()).Error; err != nil {
		c.JSON(500, gin.H{"message": "Gagal membuat tautan reset", "status": 500})
		return
	}

	link := os.Getenv("APP_URL") + "/api/auth/ppdb/send-reset-password/" + url.PathEscape(user.Email) + "/" + token
	go func() {
		_ = notifications.SendLinnkResetPassword(user.Email, user.NamaLengkap, "Kami menerima permintaan reset sandi akun PPDB anda. Klik tombol di bawah untuk membuat sandi baru. Abaikan email ini jika anda tidak memintanya.", link, "Reset Sandi")
	}()

	c.JSON(200, gin.H{"message": pesan, "status": 200})
}

// SendResetPasswordPPDB membuat sandi baru, mengirimnya lewat email, lalu
// mengarahkan pengguna kembali ke halaman login PPDB.
func SendResetPasswordPPDB(c *gin.Context) {
	email := c.Param("email")
	token := c.Param("token")
	gagal := frontendURL() + "/ppdb/login?reset=gagal"

	var jumlah int64
	config.DB.Raw("SELECT COUNT(*) FROM ppdb_password_reset_tokens WHERE email = ? AND token = ?", email, token).Scan(&jumlah)
	if jumlah == 0 {
		c.Redirect(http.StatusFound, gagal)
		return
	}

	if parsed, err := utils.VerifyJWT(token); err != nil || !parsed.Valid {
		config.DB.Exec("DELETE FROM ppdb_password_reset_tokens WHERE email = ?", email)
		c.Redirect(http.StatusFound, gagal)
		return
	}

	var user models.UserCalonSiswa
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.Redirect(http.StatusFound, gagal)
		return
	}

	sandiBaru := ResetPasswordNotRandomString(12)
	hash := utils.HashPasswordUser(sandiBaru)
	if err := config.DB.Model(&models.UserCalonSiswa{}).Where("username = ?", user.Username).Update("password", hash).Error; err != nil {
		c.Redirect(http.StatusFound, gagal)
		return
	}

	config.DB.Exec("DELETE FROM ppdb_password_reset_tokens WHERE email = ?", email)
	// Keluarkan sesi PPDB lama setelah sandi berubah.
	config.DB.Where("tokenable_id = ? AND tokenable_type = ?", user.Username, "UserCalonSiswa").Delete(&models.PersonalAccessToken{})

	go func() {
		_ = notifications.NotificationResetPassword(user.Email, user.NamaLengkap, "Sandi akun PPDB anda telah direset. Silahkan login dengan nomor registrasi dan sandi di bawah ini, lalu simpan dengan aman!", sandiBaru, user.Username)
	}()

	c.Redirect(http.StatusFound, frontendURL()+"/ppdb/login?reset=berhasil")
}
