package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Pembayaran (cicilan) dan kuitansi
// =====================================================================

var metodePembayaranSah = map[string]bool{"tunai": true, "transfer": true}

func totalDibayar(db *gorm.DB, pembayaranID uint64) float64 {
	var total float64
	db.Model(&models.PembayaranCicilan{}).
		Where("pembayaran_id = ?", pembayaranID).
		Select("COALESCE(SUM(jumlah), 0)").
		Scan(&total)
	return total
}

// sinkronStatusTagihan menyamakan kolom status dan tanggal_pembayaran pada
// tagihan dengan riwayat pembayarannya.
func sinkronStatusTagihan(db *gorm.DB, pembayaranID uint64) {
	var tagihan models.PembayaranSiswa
	if err := db.Where("id = ?", pembayaranID).First(&tagihan).Error; err != nil {
		return
	}
	dibayar := totalDibayar(db, pembayaranID)
	status := statusTagihan(tagihan.Nominal, dibayar)

	var terakhir interface{}
	var cicilan models.PembayaranCicilan
	if err := db.Where("pembayaran_id = ?", pembayaranID).
		Order("tanggal_bayar DESC, id DESC").First(&cicilan).Error; err == nil {
		terakhir = cicilan.TanggalBayar
	}

	db.Model(&models.PembayaranSiswa{}).Where("id = ?", pembayaranID).
		Updates(map[string]interface{}{"status": status, "tanggal_pembayaran": terakhir})
}

// catatCicilan menyimpan satu pembayaran bernomor kuitansi lalu menyamakan
// status tagihan. Harus dipanggil di dalam transaksi.
func catatCicilan(tx *gorm.DB, tagihan models.PembayaranSiswa, jumlah float64, tanggal time.Time, metode, keterangan, petugas string) (models.PembayaranCicilan, error) {
	cicilan := models.PembayaranCicilan{
		PembayaranId:  tagihan.Id,
		Jumlah:        jumlah,
		TanggalBayar:  tanggal,
		Metode:        metode,
		Keterangan:    keterangan,
		NomorKuitansi: fmt.Sprintf("KW-TMP-%d", time.Now().UnixNano()),
		DibuatOleh:    petugas,
	}
	if err := tx.Create(&cicilan).Error; err != nil {
		return cicilan, err
	}
	nomor := fmt.Sprintf("KW-%d-%05d", tanggal.Year(), cicilan.Id)
	if err := tx.Model(&models.PembayaranCicilan{}).Where("id = ?", cicilan.Id).Update("nomor_kuitansi", nomor).Error; err != nil {
		return cicilan, err
	}
	cicilan.NomorKuitansi = nomor
	sinkronStatusTagihan(tx, tagihan.Id)
	return cicilan, nil
}

type bayarRequest struct {
	Jumlah     float64 `json:"jumlah" binding:"required,gt=0"`
	Tanggal    string  `json:"tanggal"`
	Metode     string  `json:"metode"`
	Keterangan string  `json:"keterangan"`
}

// BayarPembayaran mencatat satu pembayaran atas tagihan (boleh sebagian).
func BayarPembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var req bayarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Jumlah pembayaran wajib diisi (lebih dari 0)", "status": 400})
		return
	}

	metode := req.Metode
	if metode == "" {
		metode = "tunai"
	}
	if !metodePembayaranSah[metode] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Metode harus tunai atau transfer", "status": 400})
		return
	}

	hariIni := services.TanggalSekolah(time.Now())
	tanggal := hariIni
	if req.Tanggal != "" {
		t, err := time.ParseInLocation("2006-01-02", req.Tanggal, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Format tanggal harus YYYY-MM-DD", "status": 400})
			return
		}
		tanggal = t
	}
	if tanggal.After(hariIni) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Tanggal pembayaran tidak boleh di masa depan", "status": 400})
		return
	}

	var tagihan models.PembayaranSiswa
	if err := config.DB.Where("id = ?", id).First(&tagihan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tagihan tidak ditemukan", "status": 404})
		return
	}

	dibayar := totalDibayar(config.DB, tagihan.Id)
	sisa := tagihan.Nominal - dibayar
	if sisa <= 0.005 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Tagihan ini sudah lunas", "status": 409})
		return
	}
	if req.Jumlah > sisa+0.005 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": fmt.Sprintf("Jumlah melebihi sisa tagihan (sisa Rp %.0f)", sisa), "status": 400})
		return
	}

	petugas := ""
	if user, ok := currentUser(c); ok {
		petugas = user.Username
	}

	var cicilan models.PembayaranCicilan
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var e error
		cicilan, e = catatCicilan(tx, tagihan, req.Jumlah, tanggal, metode, strings.TrimSpace(req.Keterangan), petugas)
		return e
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan pembayaran", "error": err.Error(), "status": 500})
		return
	}

	dibayarBaru := dibayar + req.Jumlah
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Pembayaran berhasil dicatat (kuitansi " + cicilan.NomorKuitansi + ")",
		"data":    cicilan,
		"status_tagihan": statusTagihan(tagihan.Nominal, dibayarBaru),
		"status":  201,
	})
}

// GetCicilanPembayaran menampilkan riwayat pembayaran satu tagihan.
func GetCicilanPembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var tagihan models.PembayaranSiswa
	if err := config.DB.Where("id = ?", id).First(&tagihan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tagihan tidak ditemukan", "status": 404})
		return
	}

	data := []models.PembayaranCicilan{}
	if err := config.DB.Where("pembayaran_id = ?", id).Order("tanggal_bayar ASC, id ASC").Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil riwayat pembayaran", "status": 500})
		return
	}

	dibayar := 0.0
	for _, d := range data {
		dibayar += d.Jumlah
	}
	sisa := tagihan.Nominal - dibayar
	if sisa < 0 {
		sisa = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Riwayat pembayaran berhasil ditampilkan",
		"data":    data,
		"ringkas": gin.H{
			"nominal": tagihan.Nominal,
			"dibayar": dibayar,
			"sisa":    sisa,
			"status":  statusTagihan(tagihan.Nominal, dibayar),
		},
		"status": 200,
	})
}

// DeleteCicilanPembayaran membatalkan satu pembayaran (soft delete).
func DeleteCicilanPembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var cicilan models.PembayaranCicilan
	if err := config.DB.Where("id = ?", id).First(&cicilan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Pembayaran tidak ditemukan", "status": 404})
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&cicilan).Error; err != nil {
			return err
		}
		sinkronStatusTagihan(tx, cicilan.PembayaranId)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal membatalkan pembayaran", "status": 500})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Pembayaran dibatalkan", "status": 200})
}

type kuitansiRow struct {
	NomorKuitansi string    `json:"nomor_kuitansi"`
	TanggalBayar  time.Time `json:"tanggal_bayar"`
	Jumlah        float64   `json:"jumlah"`
	Metode        string    `json:"metode"`
	Keterangan    string    `json:"keterangan"`
	DibuatOleh    string    `json:"dibuat_oleh"`
	PembayaranId  uint64    `json:"pembayaran_id"`
	Nominal       float64   `json:"nominal"`
	Nis           int       `json:"nis"`
	NamaSiswa     string    `json:"nama_siswa"`
	NamaJenis     string    `json:"nama_jenis"`
	NamaTahun     string    `json:"nama_tahun"`
	SiswaId       uint64    `json:"siswa_id"`
}

// GetKuitansiCicilan memberi data kuitansi satu pembayaran.
func GetKuitansiCicilan(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var row kuitansiRow
	res := config.DB.Table("pembayaran_cicilan").
		Select(`pembayaran_cicilan.nomor_kuitansi, pembayaran_cicilan.tanggal_bayar, pembayaran_cicilan.jumlah,
			pembayaran_cicilan.metode, COALESCE(pembayaran_cicilan.keterangan, '') AS keterangan,
			COALESCE(pembayaran_cicilan.dibuat_oleh, '') AS dibuat_oleh,
			pembayaran_cicilan.pembayaran_id, pembayaran_siswa.nominal, pembayaran_siswa.siswa_id,
			siswa.nis AS nis, siswa.nama AS nama_siswa,
			jenis_pembayaran.nama AS nama_jenis, tahun_ajaran.nama_tahun AS nama_tahun`).
		Joins("JOIN pembayaran_siswa ON pembayaran_siswa.id = pembayaran_cicilan.pembayaran_id").
		Joins("JOIN siswa ON siswa.id = pembayaran_siswa.siswa_id").
		Joins("JOIN jenis_pembayaran ON jenis_pembayaran.id = pembayaran_siswa.jenis_pembayaran_id").
		Joins("JOIN tahun_ajaran ON tahun_ajaran.id = pembayaran_siswa.tahun_ajaran_id").
		Where("pembayaran_cicilan.id = ? AND pembayaran_cicilan.deleted_at IS NULL", id).
		Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Pembayaran tidak ditemukan", "status": 404})
		return
	}

	// Terbayar sampai pembayaran ini (urut tanggal lalu id).
	var terbayar float64
	config.DB.Model(&models.PembayaranCicilan{}).
		Where("pembayaran_id = ? AND (tanggal_bayar < ? OR (tanggal_bayar = ? AND id <= ?))", row.PembayaranId, row.TanggalBayar, row.TanggalBayar, id).
		Select("COALESCE(SUM(jumlah), 0)").Scan(&terbayar)
	sisa := row.Nominal - terbayar
	if sisa < 0 {
		sisa = 0
	}

	namaKelas := ""
	var kelas models.Kelas
	if err := config.DB.Table("kelas").
		Joins("JOIN siswa_kelas ON siswa_kelas.kelas_id = kelas.id").
		Where("siswa_kelas.siswa_id = ? AND siswa_kelas.status = ?", row.SiswaId, "aktif").
		Order("siswa_kelas.id DESC").First(&kelas).Error; err == nil {
		namaKelas = strings.TrimSpace(kelas.NamaKelas + " " + kelas.Jurusan)
	}

	var sekolah models.ProfileSekolah
	config.DB.First(&sekolah)

	metode := "Tunai"
	switch row.Metode {
	case "transfer":
		metode = "Transfer"
	case "midtrans":
		metode = "Online (Midtrans)"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Kuitansi berhasil ditampilkan",
		"data": gin.H{
			"nomor_kuitansi":  row.NomorKuitansi,
			"tanggal_bayar":   row.TanggalBayar,
			"jumlah":          row.Jumlah,
			"metode":          metode,
			"keterangan":      row.Keterangan,
			"petugas":         row.DibuatOleh,
			"nis":             row.Nis,
			"nama_siswa":      row.NamaSiswa,
			"nama_kelas":      namaKelas,
			"nama_jenis":      row.NamaJenis,
			"nama_tahun":      row.NamaTahun,
			"total_tagihan":   row.Nominal,
			"terbayar":        terbayar,
			"sisa":            sisa,
			"status":          statusTagihan(row.Nominal, terbayar),
			"nama_sekolah":    sekolah.NamaSekolah,
			"alamat_sekolah":  sekolah.Alamat,
			"telp_sekolah":    sekolah.NoTelp,
			"email_sekolah":   sekolah.Email,
			"logo_sekolah":    sekolah.ImageProfile,
		},
		"status": 200,
	})
}

