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

// PembayaranCicilan adalah satu kali pembayaran atas sebuah tagihan.
type PembayaranCicilan struct {
	Id            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	PembayaranId  uint64         `gorm:"not null;index" json:"pembayaran_id"`
	Jumlah        float64        `json:"jumlah"`
	TanggalBayar  time.Time      `gorm:"type:date" json:"tanggal_bayar"`
	Metode        string         `json:"metode"` // tunai | transfer
	Keterangan    string         `json:"keterangan"`
	NomorKuitansi string         `json:"nomor_kuitansi"`
	DibuatOleh    string         `json:"dibuat_oleh"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (PembayaranCicilan) TableName() string {
	return "pembayaran_cicilan"
}

// PembayaranOnline adalah satu transaksi Midtrans (Snap) atas sebuah tagihan.
// status: pending | sukses | gagal | expire | refund
type PembayaranOnline struct {
	Id                uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderId           string     `json:"order_id"`
	PembayaranId      uint64     `gorm:"not null;index" json:"pembayaran_id"`
	SiswaId           uint64     `gorm:"not null;index" json:"siswa_id"`
	Jumlah            float64    `json:"jumlah"`
	Status            string     `json:"status"`
	TransactionStatus string     `json:"transaction_status"`
	PaymentType       string     `json:"payment_type"`
	TransactionId     string     `json:"transaction_id"`
	SnapToken         string     `json:"-"`
	RedirectUrl       string     `json:"redirect_url"`
	CicilanId         *uint64    `json:"cicilan_id"`
	ExpiresAt         *time.Time `json:"expires_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (PembayaranOnline) TableName() string {
	return "pembayaran_online"
}
