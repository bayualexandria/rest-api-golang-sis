package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Pembayaran siswa (khusus admin)
//
//   GET    /api/jenis-pembayaran            daftar jenis pembayaran
//   POST   /api/jenis-pembayaran/           tambah jenis
//   PUT    /api/jenis-pembayaran/:id        ubah jenis
//   DELETE /api/jenis-pembayaran/:id        hapus jenis
//   GET    /api/pembayaran/                 daftar (filter siswa_id, kelas_id, semester_id, status)
//   POST   /api/pembayaran/                 catat tagihan/pembayaran
//   PUT    /api/pembayaran/:id              ubah nominal, status, tanggal
//   DELETE /api/pembayaran/:id              hapus
// =====================================================================

var statusPembayaranSah = map[string]bool{"lunas": true, "cicil": true, "belum_lunas": true}

func parseTanggalOpsional(raw string) (*time.Time, bool) {
	if raw == "" {
		return nil, true
	}
	t, err := time.ParseInLocation("2006-01-02", raw, time.Now().Location())
	if err != nil {
		return nil, false
	}
	return &t, true
}

func parseIDParam(c *gin.Context, pesan string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": pesan, "status": 400})
		return 0, false
	}
	return id, true
}

// ---------------------------------------------------------------------
// Jenis pembayaran
// ---------------------------------------------------------------------

type jenisPembayaranRequest struct {
	Nama       string  `json:"nama" binding:"required"`
	Nominal    float64 `json:"nominal" binding:"required,gt=0"`
	Keterangan string  `json:"keterangan"`
}

func GetJenisPembayaran(c *gin.Context) {
	data := []models.JenisPembayaran{}
	if err := config.DB.Order("nama ASC").Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil jenis pembayaran", "status": 500})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Jenis pembayaran berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

func AddJenisPembayaran(c *gin.Context) {
	var req jenisPembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nama dan nominal (lebih dari 0) wajib diisi", "status": 400})
		return
	}

	jenis := models.JenisPembayaran{Nama: req.Nama, Nominal: req.Nominal, Keterangan: req.Keterangan}
	if err := config.DB.Create(&jenis).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan jenis pembayaran", "error": err.Error(), "status": 500})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Jenis pembayaran berhasil ditambahkan", "data": jenis, "status": 201})
}

func UpdateJenisPembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID jenis pembayaran tidak valid")
	if !ok {
		return
	}

	var jenis models.JenisPembayaran
	if err := config.DB.Where("id = ?", id).First(&jenis).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Jenis pembayaran tidak ditemukan", "status": 404})
		return
	}

	var req jenisPembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nama dan nominal (lebih dari 0) wajib diisi", "status": 400})
		return
	}

	jenis.Nama = req.Nama
	jenis.Nominal = req.Nominal
	jenis.Keterangan = req.Keterangan
	if err := config.DB.Save(&jenis).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memperbarui jenis pembayaran", "status": 500})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Jenis pembayaran berhasil diperbarui", "data": jenis, "status": 200})
}

func DeleteJenisPembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID jenis pembayaran tidak valid")
	if !ok {
		return
	}

	// Jenis yang sudah dipakai tidak boleh dihapus agar riwayat pembayaran tetap utuh
	var dipakai int64
	config.DB.Table("pembayaran_siswa").Where("jenis_pembayaran_id = ?", id).Count(&dipakai)
	if dipakai > 0 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Jenis pembayaran ini sudah dipakai pada data pembayaran siswa", "status": 409})
		return
	}

	result := config.DB.Where("id = ?", id).Delete(&models.JenisPembayaran{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus jenis pembayaran", "status": 500})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Jenis pembayaran tidak ditemukan", "status": 404})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Jenis pembayaran berhasil dihapus", "status": 200})
}

// ---------------------------------------------------------------------
// Pembayaran siswa
// ---------------------------------------------------------------------

type PembayaranItem struct {
	Id                uint64     `json:"id"`
	SiswaId           uint64     `json:"siswa_id"`
	Nis               int        `json:"nis"`
	NamaSiswa         string     `json:"nama_siswa"`
	JenisPembayaranId uint64     `json:"jenis_pembayaran_id"`
	NamaJenis         string     `json:"nama_jenis"`
	TahunAjaranId     uint64     `json:"tahun_ajaran_id"`
	NamaTahun         string     `json:"nama_tahun"`
	TanggalPembayaran *time.Time `json:"tanggal_pembayaran"`
	Nominal           float64    `json:"nominal"`
	Status            string     `json:"status"`
	Keterangan        string     `json:"keterangan"`
}

func GetPembayaran(c *gin.Context) {
	query := config.DB.Table("pembayaran_siswa").
		Select(`pembayaran_siswa.id,
			pembayaran_siswa.siswa_id,
			siswa.nis AS nis,
			siswa.nama AS nama_siswa,
			pembayaran_siswa.jenis_pembayaran_id,
			jenis_pembayaran.nama AS nama_jenis,
			pembayaran_siswa.tahun_ajaran_id,
			tahun_ajaran.nama_tahun AS nama_tahun,
			pembayaran_siswa.tanggal_pembayaran,
			pembayaran_siswa.nominal,
			pembayaran_siswa.status,
			COALESCE(pembayaran_siswa.keterangan, '') AS keterangan`).
		Joins("JOIN siswa ON siswa.id = pembayaran_siswa.siswa_id").
		Joins("JOIN jenis_pembayaran ON jenis_pembayaran.id = pembayaran_siswa.jenis_pembayaran_id").
		Joins("JOIN tahun_ajaran ON tahun_ajaran.id = pembayaran_siswa.tahun_ajaran_id")

	if v := c.Query("siswa_id"); v != "" {
		query = query.Where("pembayaran_siswa.siswa_id = ?", v)
	}
	if v := c.Query("status"); v != "" {
		if !statusPembayaranSah[v] {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Status harus lunas, cicil, atau belum_lunas", "status": 400})
			return
		}
		query = query.Where("pembayaran_siswa.status = ?", v)
	}
	if v := c.Query("kelas_id"); v != "" {
		kelasSiswa := config.DB.Table("siswa_kelas").Select("siswa_id").Where("kelas_id = ? AND status = ?", v, "aktif")
		query = query.Where("pembayaran_siswa.siswa_id IN (?)", kelasSiswa)
	}
	if v := c.Query("semester_id"); v != "" {
		semester, pesan := resolveSemester(v)
		if pesan != "" {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
			return
		}
		query = query.Where("pembayaran_siswa.tahun_ajaran_id = ?", semester.TahunAjaranID)
	}

	data := []PembayaranItem{}
	if err := query.Order("pembayaran_siswa.id DESC").Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil data pembayaran", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Data pembayaran berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

type addPembayaranRequest struct {
	SiswaId           uint64  `json:"siswa_id" binding:"required"`
	JenisPembayaranId uint64  `json:"jenis_pembayaran_id" binding:"required"`
	SemesterId        uint64  `json:"semester_id"`
	TanggalPembayaran string  `json:"tanggal_pembayaran"`
	Nominal           float64 `json:"nominal"`
	Status            string  `json:"status"`
	Keterangan        string  `json:"keterangan"`
}

func AddPembayaran(c *gin.Context) {
	var req addPembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Siswa dan jenis pembayaran wajib diisi", "status": 400})
		return
	}

	status := req.Status
	if status == "" {
		status = "belum_lunas"
	}
	if !statusPembayaranSah[status] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Status harus lunas, cicil, atau belum_lunas", "status": 400})
		return
	}
	if req.Nominal < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tidak boleh negatif", "status": 400})
		return
	}

	tanggal, okTanggal := parseTanggalOpsional(req.TanggalPembayaran)
	if !okTanggal {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Format tanggal harus YYYY-MM-DD", "status": 400})
		return
	}

	if !rowExists("siswa", req.SiswaId) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Siswa tidak ditemukan", "status": 404})
		return
	}

	var jenis models.JenisPembayaran
	if err := config.DB.Where("id = ?", req.JenisPembayaranId).First(&jenis).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Jenis pembayaran tidak ditemukan", "status": 404})
		return
	}

	semesterRaw := ""
	if req.SemesterId != 0 {
		semesterRaw = strconv.FormatUint(req.SemesterId, 10)
	}
	semester, pesan := resolveSemester(semesterRaw)
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	nominal := req.Nominal
	if nominal == 0 {
		nominal = jenis.Nominal
	}
	if status == "lunas" && tanggal == nil {
		sekarang := time.Now()
		tanggal = &sekarang
	}

	pembayaran := models.PembayaranSiswa{
		SiswaId:           req.SiswaId,
		JenisPembayaranId: req.JenisPembayaranId,
		TahunAjaranId:     semester.TahunAjaranID,
		TanggalPembayaran: tanggal,
		Nominal:           nominal,
		Status:            status,
		Keterangan:        req.Keterangan,
	}
	if err := config.DB.Create(&pembayaran).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan pembayaran", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Pembayaran berhasil dicatat", "data": pembayaran, "status": 201})
}

type updatePembayaranRequest struct {
	Nominal           float64 `json:"nominal" binding:"required,gt=0"`
	Status            string  `json:"status" binding:"required"`
	TanggalPembayaran string  `json:"tanggal_pembayaran"`
	Keterangan        string  `json:"keterangan"`
}

func UpdatePembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var pembayaran models.PembayaranSiswa
	if err := config.DB.Where("id = ?", id).First(&pembayaran).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Pembayaran tidak ditemukan", "status": 404})
		return
	}

	var req updatePembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal (lebih dari 0) dan status wajib diisi", "status": 400})
		return
	}
	if !statusPembayaranSah[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Status harus lunas, cicil, atau belum_lunas", "status": 400})
		return
	}

	tanggal, okTanggal := parseTanggalOpsional(req.TanggalPembayaran)
	if !okTanggal {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Format tanggal harus YYYY-MM-DD", "status": 400})
		return
	}
	if req.Status == "lunas" && tanggal == nil {
		sekarang := time.Now()
		tanggal = &sekarang
	}

	pembayaran.Nominal = req.Nominal
	pembayaran.Status = req.Status
	pembayaran.TanggalPembayaran = tanggal
	pembayaran.Keterangan = req.Keterangan
	if err := config.DB.Save(&pembayaran).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memperbarui pembayaran", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Pembayaran berhasil diperbarui", "data": pembayaran, "status": 200})
}

func DeletePembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	result := config.DB.Where("id = ?", id).Delete(&models.PembayaranSiswa{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus pembayaran", "status": 500})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Pembayaran tidak ditemukan", "status": 404})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Pembayaran berhasil dihapus", "status": 200})
}
