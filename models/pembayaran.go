package models

import (
	"time"

	"gorm.io/gorm"
)

// JenisPembayaran adalah master jenis tagihan (SPP, uang gedung, seragam, dst).
type JenisPembayaran struct {
	Id         uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Nama       string         `json:"nama"`
	Nominal    float64        `json:"nominal"`
	Keterangan string         `json:"keterangan"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (JenisPembayaran) TableName() string {
	return "jenis_pembayaran"
}

// PembayaranSiswa adalah catatan tagihan/pembayaran satu siswa.
// Status: lunas, cicil, atau belum_lunas.
type PembayaranSiswa struct {
	Id                uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	SiswaId           uint64     `gorm:"not null;index" json:"siswa_id"`
	JenisPembayaranId uint64     `gorm:"not null;index" json:"jenis_pembayaran_id"`
	TahunAjaranId     uint64     `gorm:"not null;index" json:"tahun_ajaran_id"`
	TanggalPembayaran *time.Time `json:"tanggal_pembayaran"`
	Nominal           float64    `json:"nominal"`
	Status            string     `json:"status"`
	Keterangan        string     `json:"keterangan"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (PembayaranSiswa) TableName() string {
	return "pembayaran_siswa"
}
