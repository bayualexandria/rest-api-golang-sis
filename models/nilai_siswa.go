package models

import "time"

// NilaiSiswa menyimpan nilai satu siswa pada satu penilaian.
type NilaiSiswa struct {
	Id          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PenilaianId uint64    `gorm:"not null;index" json:"penilaian_id"`
	SiswaId     uint64    `gorm:"not null;index" json:"siswa_id"`
	Nilai       *float64  `json:"nilai"`
	Predikat    string    `json:"predikat"`
	Catatan     string    `json:"catatan"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (NilaiSiswa) TableName() string {
	return "nilai_siswa"
}
