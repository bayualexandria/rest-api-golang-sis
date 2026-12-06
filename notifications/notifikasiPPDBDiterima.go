package notifications

import (
	"backend-api/notifications/mailers"
	"os"
)

// NotifikasiPPDBDiterima memberi tahu calon siswa bahwa ia diterima dan
// menyebutkan NIS yang dipakai sebagai username login. Password tidak dikirim.
func NotifikasiPPDBDiterima(to, name, nis string) error {
	mailer := mailers.NewMailer()

	// Alamat halaman login siswa; atur FRONTEND_URL di .env (tanpa garis miring di akhir).
	loginURL := os.Getenv("FRONTEND_URL")
	if loginURL == "" {
		loginURL = "https://sis.dev-coding.web.id"
	}
	loginURL += "/login-siswa"

	email := mailers.WelcomeMail{
		To:          to,
		NameSubject: "Selamat, Anda Diterima",
		Name:        name,
		Message:     "Selamat, anda dinyatakan lolos seleksi PPDB dan telah terdaftar sebagai siswa. Silahkan login menggunakan NIS sebagai username dan password yang sama dengan akun PPDB anda.",
		Password:    "",
		Username:    nis,
		URL:         loginURL,
		NameButton:  "Login Siswa",
	}

	to, subject, body := email.Build()
	return mailer.Send(to, subject, body)
}
