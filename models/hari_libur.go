package models

import "time"

// HariLibur adalah tanggal tanpa absensi selain hari Minggu
// (libur nasional, cuti bersama, atau libur sekolah).
type HariLibur struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Tanggal    time.Time `gorm:"type:date;not null;uniqueIndex" json:"tanggal"`
	Keterangan string    `gorm:"size:150;not null" json:"keterangan"`
	Jenis      string    `gorm:"size:20;not null;default:nasional" json:"jenis"` // nasional | cuti_bersama | libur_sekolah
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (HariLibur) TableName() string {
	return "hari_libur"
}
