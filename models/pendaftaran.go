package models

import (
	"time"

	"gorm.io/gorm"
)

type Pendaftaran struct {
	Id                 uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	NomorPendaftaran   string    `gorm:"not null;index" json:"nomor_pendaftaran"`
	IdJalurPendaftaran int       `gorm:"not null;index" json:"id_jalur_pendaftaran"`
	TanggalDaftar      string    `gorm:"not null;index" json:"tanggal_daftar"`
	StatusVerifikasi   string    `gorm:"not null" json:"status_verifikasi"`
	CatatanVerifikasi  string    `gorm:"not null" json:"catatan_verifikasi"`
	StatusKelulusan    string    `gorm:"not null" json:"status_kelulusan"`
	// NisSiswa terisi setelah data calon siswa dipindahkan menjadi data siswa.
	NisSiswa           *uint64   `json:"nis_siswa"`
	// LaporDiriAt terisi ketika calon siswa yang lolos mengonfirmasi lapor diri.
	LaporDiriAt        *time.Time `json:"lapor_diri_at"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Pendaftaran) TableName() string {
	return "pendaftaran"
}
