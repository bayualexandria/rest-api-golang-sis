package controllers

import (
	"backend-api/models"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// =====================================================================
// Pemindahan data PPDB ke data siswa
//
// Dipanggil ketika admin mengubah status verifikasi pendaftaran menjadi
// "Diverifikasi" (calon siswa lolos). Dalam satu transaksi dibuat:
//   - akun users   (username = NIS baru, status siswa, password = password akun PPDB)
//   - data siswa   (nama, ttl, jenis kelamin, alamat, no hp dari data PPDB)
//   - relasi siswa_orang_tua (menghubungkan data orang tua dari formulir)
// Data calon siswa, orang tua, dan dokumen persyaratan tetap tersimpan
// sebagai arsip pendaftaran.
// =====================================================================

// errPPDB adalah error yang pesannya aman ditampilkan ke admin.
type errPPDB string

func (e errPPDB) Error() string { return string(e) }

type hasilPindahSiswa struct {
	Nis   uint64
	Nama  string
	Email string
}

// buatNisBaru membuat NIS berformat <tahun><4 digit urut>, misalnya 20260001.
// Soft-deleted siswa ikut dihitung karena kolom nis bersifat unik.
func buatNisBaru(tx *gorm.DB) (uint64, error) {
	awal := uint64(time.Now().Year()) * 10000
	akhir := awal + 9999

	var maks uint64
	if err := tx.Table("siswa").
		Select("COALESCE(MAX(nis), 0)").
		Where("nis >= ? AND nis <= ?", awal, akhir).
		Scan(&maks).Error; err != nil {
		return 0, err
	}
	if maks == 0 {
		return awal + 1, nil
	}
	if maks >= akhir {
		return 0, errPPDB("Kuota NIS tahun ini sudah penuh")
	}
	return maks + 1, nil
}

func pindahkanKeDataSiswa(tx *gorm.DB, username string) (hasilPindahSiswa, error) {
	var hasil hasilPindahSiswa

	var userCalon models.UserCalonSiswa
	if err := tx.Where("username = ?", username).First(&userCalon).Error; err != nil {
		return hasil, errPPDB("Akun calon siswa tidak ditemukan")
	}

	var calon models.CalonSiswa
	if err := tx.Where("id_user_calon_siswa = ?", username).First(&calon).Error; err != nil {
		return hasil, errPPDB("Formulir calon siswa belum diisi, data belum bisa dipindahkan")
	}

	var orangTua models.OrangTua
	adaOrangTua := true
	if err := tx.Where("id_siswa = ?", username).First(&orangTua).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return hasil, err
		}
		adaOrangTua = false
	}

	email := strings.TrimSpace(userCalon.Email)
	if email == "" {
		return hasil, errPPDB("Email calon siswa kosong, data belum bisa dipindahkan")
	}
	var jumlahEmail int64
	if err := tx.Unscoped().Model(&models.User{}).Where("email = ?", email).Count(&jumlahEmail).Error; err != nil {
		return hasil, err
	}
	if jumlahEmail > 0 {
		return hasil, errPPDB("Email calon siswa sudah dipakai akun lain, data belum bisa dipindahkan")
	}

	nis, err := buatNisBaru(tx)
	if err != nil {
		return hasil, err
	}

	noHp := strings.TrimSpace(userCalon.NomorHp)
	if noHp == "" && adaOrangTua {
		noHp = orangTua.NomorTelepon
	}

	nama := strings.TrimSpace(calon.NamaLengkap)
	if nama == "" {
		nama = userCalon.NamaLengkap
	}

	nisStr := strconv.FormatUint(nis, 10)

	// Akun login siswa. Password memakai hash akun PPDB, jadi tidak ada password default.
	if err := tx.Model(&models.User{}).Create(map[string]interface{}{
		"username":          nisStr,
		"name":              nama,
		"email":             email,
		"email_verified_at": time.Now().Format("2006-01-02 15:04:05"),
		"password":          userCalon.Password,
		"status_id":         4, // siswa
	}).Error; err != nil {
		return hasil, err
	}

	siswa := models.Siswa{
		Nis:          int(nis),
		Nama:         nama,
		Ttl:          calon.Ttl,
		JenisKelamin: calon.JenisKelamin,
		NoHp:         noHp,
		Alamat:       calon.Alamat,
		ImageProfile: "storage/logo-pendidikan.png",
	}
	if err := tx.Create(&siswa).Error; err != nil {
		return hasil, err
	}
	// Siswa baru dari PPDB berstatus Aktif (id 1 pada tabel status_siswa).
	if err := tx.Table("siswa").Where("id = ?", siswa.Id).Update("status_siswa_id", 1).Error; err != nil {
		return hasil, err
	}

	if adaOrangTua {
		now := time.Now()
		if err := tx.Table("siswa_orang_tua").Create(map[string]interface{}{
			"siswa_id":     siswa.Id,
			"orang_tua_id": orangTua.Id,
			"hubungan":     "Orang Tua",
			"is_primary":   1,
			"created_at":   now,
			"updated_at":   now,
		}).Error; err != nil {
			return hasil, err
		}
	}

	hasil.Nis = nis
	hasil.Nama = nama
	hasil.Email = email
	return hasil, nil
}

// arsipkanDataPPDB menyembunyikan (soft delete) data PPDB calon siswa yang
// sudah lulus dan menjadi siswa: akun PPDB, formulir, dokumen persyaratan, dan
// pendaftaran. Data orang tua tidak ikut karena sudah dihubungkan ke siswa lewat
// siswa_orang_tua. Sesi login PPDB lama juga dikeluarkan.
func arsipkanDataPPDB(tx *gorm.DB, username string) error {
	if err := tx.Where("tokenable_id = ? AND tokenable_type = ?", username, "UserCalonSiswa").
		Delete(&models.PersonalAccessToken{}).Error; err != nil {
		return err
	}
	if err := tx.Where("id_user_calon_siswa = ?", username).
		Delete(&models.DokumenPersyaratanCalonSiswa{}).Error; err != nil {
		return err
	}
	if err := tx.Where("id_user_calon_siswa = ?", username).
		Delete(&models.CalonSiswa{}).Error; err != nil {
		return err
	}
	if err := tx.Where("nomor_pendaftaran = ?", username).
		Delete(&models.Pendaftaran{}).Error; err != nil {
		return err
	}
	return tx.Where("username = ?", username).
		Delete(&models.UserCalonSiswa{}).Error
}
