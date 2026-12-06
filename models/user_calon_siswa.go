package models

import (
	"time"

	"gorm.io/gorm"
)

type UserCalonSiswa struct {
	NamaLengkap string `json:"nama_lengkap"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	NomorHp        string `json:"nomor_hp"`
	Password    string `json:"-"` // hash tidak pernah dikirim ke klien
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (UserCalonSiswa) TableName() string {
	return "user_calon_siswa"
}
