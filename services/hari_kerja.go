package services

import (
	"backend-api/models"
	"errors"
	"time"

	"gorm.io/gorm"
)

// ZonaSekolah adalah zona waktu sekolah (WIT). Bila data zona tidak tersedia di
// server, dipakai UTC+9 tetap.
func ZonaSekolah() *time.Location {
	loc, err := time.LoadLocation("Asia/Jayapura")
	if err != nil {
		return time.FixedZone("WIT", 9*60*60)
	}
	return loc
}

// TanggalSekolah mengembalikan tanggal (pukul 00.00) menurut kalender zona
// sekolah, dibentuk di time.Local supaya tersimpan ke kolom DATE tanpa
// bergeser hari oleh driver database.
func TanggalSekolah(t time.Time) time.Time {
	t = t.In(ZonaSekolah())
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// CekHariLibur memeriksa apakah suatu tanggal bukan hari absensi: hari Minggu
// atau tanggal yang terdaftar di tabel hari_libur. Pada hari tersebut tidak ada
// absensi HADIR maupun ALPA.
func CekHariLibur(db *gorm.DB, tanggal time.Time) (bool, string, error) {
	if tanggal.Weekday() == time.Sunday {
		return true, "Hari Minggu", nil
	}

	var libur models.HariLibur
	err := db.Where("tanggal = ?", tanggal).First(&libur).Error
	if err == nil {
		return true, libur.Keterangan, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, "", nil
	}
	return false, "", err
}

// JamMasukSekolah mengembalikan jam masuk sekolah (HH:MM). Absen masuk setelah
// jam ini berstatus Terlambat. Bila belum diatur, dipakai 07:00.
func JamMasukSekolah(db *gorm.DB) string {
	var p models.PengaturanAbsensi
	if err := db.Where("id = ?", 1).First(&p).Error; err != nil || len(p.JamMasuk) != 5 {
		return "07:00"
	}
	return p.JamMasuk
}
