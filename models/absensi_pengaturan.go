package models

import "time"

// PengaturanAbsensi berisi jam masuk sekolah (satu baris, id = 1). Absen masuk
// setelah jam ini berstatus Terlambat.
type PengaturanAbsensi struct {
	Id        uint64    `gorm:"primaryKey" json:"id"`
	JamMasuk  string    `json:"jam_masuk"` // HH:MM
	UpdatedAt time.Time `json:"updated_at"`
}

func (PengaturanAbsensi) TableName() string {
	return "absensi_pengaturan"
}
