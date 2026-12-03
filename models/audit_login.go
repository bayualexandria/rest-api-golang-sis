package models

import "time"

// AuditLogin mencatat setiap percobaan login (berhasil maupun gagal).
// Password tidak pernah disimpan.
type AuditLogin struct {
	Id         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username   string    `json:"username"`
	Tipe       string    `json:"tipe"`   // admin | siswa | ppdb
	Status     string    `json:"status"` // berhasil | gagal
	Keterangan string    `json:"keterangan"`
	IpAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}

func (AuditLogin) TableName() string {
	return "audit_login"
}
