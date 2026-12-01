package models

import "time"

// CatatanPerkembangan adalah catatan guru/wali kelas tentang perkembangan seorang siswa.
type CatatanPerkembangan struct {
	Id         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	SiswaId    uint64    `gorm:"not null;index" json:"siswa_id"`
	GuruId     uint64    `gorm:"not null;index" json:"guru_id"`
	SemesterId uint64    `gorm:"not null;index" json:"semester_id"`
	Tanggal    time.Time `json:"tanggal"`
	Kategori   string    `json:"kategori"`
	Catatan    string    `json:"catatan"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (CatatanPerkembangan) TableName() string {
	return "catatan_perkembangan"
}
