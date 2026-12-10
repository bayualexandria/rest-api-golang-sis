package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Surat sakit / izin pada absensi
//
//   POST /api/saya/absensi/izin        (siswa)  multipart: tanggal, jenis S|I, keterangan, lampiran
//   GET  /api/absensi/lampiran/:id     (admin, wali kelas, siswa pemilik)
//
// Sakit wajib menyertakan surat (PDF, JPG, atau PNG, maksimal 5 MB). Izin boleh
// dengan atau tanpa surat. Berkas disimpan di folder privat (PRIVATE_STORAGE,
// bawaan "storage_private"), bukan folder publik, dan hanya dapat diunduh lewat
// endpoint di atas setelah hak aksesnya diperiksa.
// =====================================================================

const maksUkuranSurat = 5 << 20 // 5 MB

var tipeSuratSah = map[string]string{
	".pdf":  "application/pdf",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
}

// errSurat adalah kesalahan validasi surat yang pesannya aman ditampilkan.
type errSurat string

func (e errSurat) Error() string { return string(e) }

func direktoriSurat() string {
	d := strings.TrimSpace(os.Getenv("PRIVATE_STORAGE"))
	if d == "" {
		d = "storage_private"
	}
	return d
}

// simpanSurat memeriksa lalu menyimpan surat dan mengembalikan path relatifnya.
// Jenis berkas dicek dari ekstensi dan dari isi berkas.
func simpanSurat(file *multipart.FileHeader, siswaKelasID uint64, tanggal time.Time) (string, error) {
	if file.Size <= 0 {
		return "", errSurat("Berkas surat kosong")
	}
	if file.Size > maksUkuranSurat {
		return "", errSurat("Ukuran surat maksimal 5 MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	tipe, ok := tipeSuratSah[ext]
	if !ok {
		return "", errSurat("Format surat harus PDF, JPG, atau PNG")
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	kepala := make([]byte, 512)
	n, _ := io.ReadFull(src, kepala)
	if http.DetectContentType(kepala[:n]) != tipe {
		return "", errSurat("Isi berkas tidak sesuai dengan formatnya (PDF, JPG, atau PNG)")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	acak := make([]byte, 8)
	if _, err := rand.Read(acak); err != nil {
		return "", err
	}
	rel := filepath.Join("surat", tanggal.Format("2006"),
		fmt.Sprintf("%d-%s-%s%s", siswaKelasID, tanggal.Format("20060102"), hex.EncodeToString(acak), ext))
	penuh := filepath.Join(direktoriSurat(), rel)

	if err := os.MkdirAll(filepath.Dir(penuh), 0o750); err != nil {
		return "", err
	}
	dst, err := os.OpenFile(penuh, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(penuh)
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

// jalurSurat mengubah path relatif menjadi path berkas, dan menolak path yang
// keluar dari folder surat.
func jalurSurat(rel string) (string, bool) {
	bersih := filepath.Clean(filepath.FromSlash(rel))
	if bersih == "." || filepath.IsAbs(bersih) || strings.HasPrefix(bersih, "..") {
		return "", false
	}
	return filepath.Join(direktoriSurat(), bersih), true
}

func hapusSurat(rel string) {
	if rel == "" {
		return
	}
	if penuh, ok := jalurSurat(rel); ok {
		os.Remove(penuh)
	}
}

// GetLampiranAbsensi mengirim surat sakit/izin setelah memeriksa hak akses.
func GetLampiranAbsensi(c *gin.Context) {
	id, ok := parseIDParam(c, "ID absensi tidak valid")
	if !ok {
		return
	}

	var absensi models.AbsensiSiswa
	if err := config.DB.Where("id = ?", id).First(&absensi).Error; err != nil || absensi.Lampiran == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Surat tidak ditemukan", "status": 404})
		return
	}

	var sk models.SiswaKelas
	if err := config.DB.Where("id = ?", absensi.SiswaKelasID).First(&sk).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Data siswa kelas tidak ditemukan", "status": 404})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}

	boleh := false
	switch user.StatusId {
	case 1:
		boleh = true
	case 2:
		boleh = bolehAksesKelas(user, sk.KelasID)
	case 4:
		var siswa models.Siswa
		if err := config.DB.Where("nis = ?", user.Username).First(&siswa).Error; err == nil && siswa.Id == sk.SiswaID {
			boleh = true
		}
	}
	if !boleh {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda tidak berhak melihat surat ini", "status": 403})
		return
	}

	penuh, aman := jalurSurat(*absensi.Lampiran)
	if !aman {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Surat tidak ditemukan", "status": 404})
		return
	}
	if _, err := os.Stat(penuh); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Berkas surat tidak ada di server", "status": 404})
		return
	}

	c.Header("Content-Disposition", "inline; filename=\"surat-"+filepath.Base(penuh)+"\"")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.File(penuh)
}

// AjukanIzinSaya mencatat sakit atau izin yang diajukan siswa dari aplikasi.
func AjukanIzinSaya(c *gin.Context) {
	siswa, sk, ok := siswaSaya(c)
	if !ok {
		return
	}
	_ = siswa

	jenis := strings.ToUpper(strings.TrimSpace(c.PostForm("jenis")))
	if jenis != "S" && jenis != "I" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Jenis harus Sakit (S) atau Izin (I)", "status": 400})
		return
	}

	tanggal, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(c.PostForm("tanggal")), time.Local)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal harus berformat YYYY-MM-DD", "status": 400})
		return
	}
	hariIni := services.TanggalSekolah(time.Now())
	if tanggal.Before(hariIni.AddDate(0, 0, -7)) || tanggal.After(hariIni.AddDate(0, 0, 14)) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal hanya boleh 7 hari ke belakang sampai 14 hari ke depan", "status": 400})
		return
	}

	libur, alasan, err := services.CekHariLibur(config.DB, tanggal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa hari libur", "status": 500})
		return
	}
	if libur {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tidak ada absensi pada tanggal ini (" + alasan + ")", "status": 400})
		return
	}

	var semester models.Semester
	if err := config.DB.Where("tahun_ajaran_id = ? AND is_active = ?", sk.TahunAjaranID, true).First(&semester).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Semester aktif tidak ditemukan", "status": 400})
		return
	}

	var status models.StatusKehadiran
	if err := config.DB.Where("kode = ?", jenis).First(&status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Status kehadiran tidak ditemukan", "status": 500})
		return
	}

	keterangan := strings.TrimSpace(c.PostForm("keterangan"))
	file, _ := c.FormFile("lampiran")

	var existing models.AbsensiSiswa
	errCari := config.DB.Where("siswa_kelas_id = ? AND tanggal = ?", sk.ID, tanggal).First(&existing).Error
	ada := errCari == nil
	if errCari != nil && !errors.Is(errCari, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa absensi", "status": 500})
		return
	}
	if ada && existing.JamMasuk != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Anda sudah tercatat hadir pada tanggal ini", "status": 409})
		return
	}
	lampiranLama := ada && existing.Lampiran != nil

	if jenis == "S" && file == nil && !lampiranLama {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Surat sakit wajib diunggah (PDF, JPG, atau PNG)", "status": 400})
		return
	}
	if jenis == "I" && file == nil && !lampiranLama && keterangan == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Isi alasan izin atau lampirkan surat izin", "status": 400})
		return
	}

	lampiranBaru := ""
	if file != nil {
		rel, errSimpan := simpanSurat(file, sk.ID, tanggal)
		if errSimpan != nil {
			var pesan errSurat
			if errors.As(errSimpan, &pesan) {
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": pesan.Error(), "status": 400})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan surat", "status": 500})
			return
		}
		lampiranBaru = rel
	}

	var ket interface{}
	if keterangan != "" {
		ket = keterangan
	}

	var errSimpanDB error
	if ada {
		data := map[string]interface{}{"status_kehadiran_id": status.ID, "keterangan": ket}
		if lampiranBaru != "" {
			data["lampiran"] = lampiranBaru
		}
		errSimpanDB = config.DB.Model(&models.AbsensiSiswa{}).Where("id = ?", existing.ID).Updates(data).Error
	} else {
		baru := models.AbsensiSiswa{
			SiswaKelasID:      sk.ID,
			SemesterID:        semester.Id,
			StatusKehadiranID: status.ID,
			Tanggal:           tanggal,
		}
		if keterangan != "" {
			baru.Keterangan = &keterangan
		}
		if lampiranBaru != "" {
			baru.Lampiran = &lampiranBaru
		}
		errSimpanDB = config.DB.Create(&baru).Error
	}
	if errSimpanDB != nil {
		hapusSurat(lampiranBaru)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan pengajuan", "status": 500})
		return
	}
	if lampiranBaru != "" && lampiranLama {
		hapusSurat(*existing.Lampiran)
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Pengajuan " + status.NamaStatus + " berhasil dicatat", "status": 200})
}
