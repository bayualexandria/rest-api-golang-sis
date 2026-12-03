package models

import "time"

// PengaturanPPDB berisi jadwal PPDB yang diatur admin (satu baris, id = 1).
// Tanggal disimpan sebagai teks YYYY-MM-DD; kosong berarti belum diatur.
type PengaturanPPDB struct {
	Id                uint64    `gorm:"primaryKey" json:"id"`
	TahunAjaran       string    `json:"tahun_ajaran"`
	PendaftaranMulai  string    `json:"pendaftaran_mulai"`
	PendaftaranSelesai string   `json:"pendaftaran_selesai"`
	TanggalTes        string    `json:"tanggal_tes"`
	JamTes            string    `json:"jam_tes"`
	LokasiTes         string    `json:"lokasi_tes"`
	TanggalPengumuman string    `json:"tanggal_pengumuman"`
	BatasLaporDiri    string    `json:"batas_lapor_diri"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (PengaturanPPDB) TableName() string {
	return "ppdb_pengaturan"
}
