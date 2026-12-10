package models

import (
	"time"

)

type AbsensiSiswa struct {
	ID uint64 `gorm:"primaryKey;autoIncrement" json:"id"`

	SiswaKelasID uint64 `gorm:"not null;index" json:"siswa_kelas_id"`

	SemesterID uint64 `gorm:"not null;index" json:"semester_id"`

	Tanggal time.Time `gorm:"type:date;not null;index" json:"tanggal"`

	StatusKehadiranID uint64 `gorm:"not null;index" json:"status_kehadiran_id"`

	Keterangan *string `gorm:"type:text" json:"keterangan"`
	Lampiran          *string   `gorm:"size:255" json:"-"` // path surat sakit/izin (folder privat)

	JamMasuk *string `gorm:"type:time" json:"jam_masuk"` // HH:MM:SS

	JamKeluar *string `gorm:"type:time" json:"jam_keluar"` // HH:MM:SS

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

}

func (AbsensiSiswa) TableName() string {
	return "absensi_siswa"
}
