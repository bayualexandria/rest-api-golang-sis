package models

import (
	"time"

	"gorm.io/gorm"
)

// KontenWebsite menyimpan konten website publik: berita, fasilitas, dan prestasi.
// DataTambahan berisi JSON khusus per tipe, misalnya:
//   fasilitas: {"kegiatan": ["..."], "spesifikasi": "..."}
//   prestasi : {"year": "2026", "level": "...", "peraih": "...", "penyelenggara": "..."}
type KontenWebsite struct {
	Id           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Tipe         string         `json:"tipe"`
	Judul        string         `json:"judul"`
	Kategori     string         `json:"kategori"`
	Ikon         string         `json:"ikon"`
	Ringkasan    string         `json:"ringkasan"`
	Isi          string         `json:"isi"`
	Penulis      string         `json:"penulis"`
	Tanggal      *time.Time     `json:"tanggal"`
	Unggulan     bool           `json:"unggulan"`
	DataTambahan string         `json:"data_tambahan"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (KontenWebsite) TableName() string {
	return "konten_website"
}
