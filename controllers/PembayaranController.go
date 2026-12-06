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
//   GET    /api/pembayaran/                 daftar tagihan (filter siswa_id, kelas_id, semester_id, status)
//   POST   /api/pembayaran/                 buat tagihan satu siswa
//   POST   /api/pembayaran/kelas            buat tagihan untuk seluruh siswa satu kelas
//   PUT    /api/pembayaran/:id              ubah nominal / keterangan tagihan
//   DELETE /api/pembayaran/:id              hapus tagihan (hanya bila belum ada pembayaran)
//   POST   /api/pembayaran/:id/bayar        catat pembayaran (bisa dicicil)
//   GET    /api/pembayaran/:id/cicilan      riwayat pembayaran sebuah tagihan
//   DELETE /api/pembayaran/cicilan/:id      batalkan satu pembayaran
//   GET    /api/pembayaran/cicilan/:id/kuitansi   data kuitansi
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

// sqlDibayar menghitung total yang sudah dibayar untuk sebuah tagihan.
const sqlDibayar = `COALESCE((SELECT SUM(pembayaran_cicilan.jumlah) FROM pembayaran_cicilan
	WHERE pembayaran_cicilan.pembayaran_id = pembayaran_siswa.id
	AND pembayaran_cicilan.deleted_at IS NULL), 0)`

// statusTagihan: lunas bila terbayar penuh, cicil bila terbayar sebagian.
func statusTagihan(nominal, dibayar float64) string {
	switch {
	case dibayar <= 0:
		return "belum_lunas"
	case dibayar+0.005 >= nominal:
		return "lunas"
	default:
		return "cicil"
	}
}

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
	Nominal           float64    `json:"nominal"` // total tagihan
	Dibayar           float64    `json:"dibayar"`
	Sisa              float64    `json:"sisa" gorm:"-"`
	OnlineUrl         string     `json:"online_url,omitempty" gorm:"-"` // tautan Midtrans yang masih berlaku
	OnlineOrderId     string     `json:"online_order_id,omitempty" gorm:"-"`
	Status            string     `json:"status"`
	Keterangan        string     `json:"keterangan"`
}

// pembayaranSelect adalah kolom bersama untuk daftar tagihan.
const pembayaranSelect = `pembayaran_siswa.id,
	pembayaran_siswa.siswa_id,
	siswa.nis AS nis,
	siswa.nama AS nama_siswa,
	pembayaran_siswa.jenis_pembayaran_id,
	jenis_pembayaran.nama AS nama_jenis,
	pembayaran_siswa.tahun_ajaran_id,
	tahun_ajaran.nama_tahun AS nama_tahun,
	pembayaran_siswa.tanggal_pembayaran,
	pembayaran_siswa.nominal,
	` + sqlDibayar + ` AS dibayar,
	pembayaran_siswa.status,
	COALESCE(pembayaran_siswa.keterangan, '') AS keterangan`

// lengkapiPembayaran mengisi status dan sisa dari jumlah yang sudah dibayar.
func lengkapiPembayaran(data []PembayaranItem) {
	for i := range data {
		data[i].Status = statusTagihan(data[i].Nominal, data[i].Dibayar)
		sisa := data[i].Nominal - data[i].Dibayar
		if sisa < 0 {
			sisa = 0
		}
		data[i].Sisa = sisa
	}
}

func GetPembayaran(c *gin.Context) {
	query := config.DB.Table("pembayaran_siswa").
		Select(pembayaranSelect).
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
		switch v {
		case "lunas":
			query = query.Where(sqlDibayar + " + 0.005 >= pembayaran_siswa.nominal AND " + sqlDibayar + " > 0")
		case "cicil":
			query = query.Where(sqlDibayar + " > 0 AND " + sqlDibayar + " + 0.005 < pembayaran_siswa.nominal")
		default:
			query = query.Where(sqlDibayar + " <= 0")
		}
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
	lengkapiPembayaran(data)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Data pembayaran berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

type addPembayaranRequest struct {
	SiswaId           uint64  `json:"siswa_id" binding:"required"`
	JenisPembayaranId uint64  `json:"jenis_pembayaran_id" binding:"required"`
	SemesterId        uint64  `json:"semester_id"`
	Nominal           float64 `json:"nominal"`
	Keterangan        string  `json:"keterangan"`
}

// AddPembayaran membuat tagihan untuk satu siswa. Pembayarannya dicatat
// terpisah lewat BayarPembayaran.
func AddPembayaran(c *gin.Context) {
	var req addPembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Siswa dan jenis pembayaran wajib diisi", "status": 400})
		return
	}
	if req.Nominal < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tidak boleh negatif", "status": 400})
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
	if nominal <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tagihan harus lebih dari 0", "status": 400})
		return
	}

	var jumlah int64
	config.DB.Model(&models.PembayaranSiswa{}).
		Where("siswa_id = ? AND jenis_pembayaran_id = ? AND tahun_ajaran_id = ?", req.SiswaId, req.JenisPembayaranId, semester.TahunAjaranID).
		Count(&jumlah)
	if jumlah > 0 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Tagihan jenis ini untuk siswa pada tahun ajaran tersebut sudah ada", "status": 409})
		return
	}

	pembayaran := models.PembayaranSiswa{
		SiswaId:           req.SiswaId,
		JenisPembayaranId: req.JenisPembayaranId,
		TahunAjaranId:     semester.TahunAjaranID,
		Nominal:           nominal,
		Status:            "belum_lunas",
		Keterangan:        req.Keterangan,
	}
	if err := config.DB.Create(&pembayaran).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan tagihan", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Tagihan berhasil dibuat", "data": pembayaran, "status": 201})
}

type tagihanKelasRequest struct {
	KelasId           uint64  `json:"kelas_id" binding:"required"`
	JenisPembayaranId uint64  `json:"jenis_pembayaran_id" binding:"required"`
	SemesterId        uint64  `json:"semester_id"`
	Nominal           float64 `json:"nominal"`
	Keterangan        string  `json:"keterangan"`
}

// TagihanKelas membuat tagihan yang sama untuk semua siswa aktif di satu kelas.
// Siswa yang sudah punya tagihan jenis itu pada tahun ajaran yang sama dilewati.
func TagihanKelas(c *gin.Context) {
	var req tagihanKelasRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Nominal < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Kelas dan jenis pembayaran wajib diisi", "status": 400})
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
	if nominal <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tagihan harus lebih dari 0", "status": 400})
		return
	}

	var siswaIDs []uint64
	if err := config.DB.Table("siswa_kelas").
		Where("kelas_id = ? AND tahun_ajaran_id = ? AND status = ?", req.KelasId, semester.TahunAjaranID, "aktif").
		Pluck("siswa_id", &siswaIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil siswa kelas", "status": 500})
		return
	}
	if len(siswaIDs) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tidak ada siswa aktif pada kelas ini", "status": 404})
		return
	}

	var sudahAda []uint64
	config.DB.Model(&models.PembayaranSiswa{}).
		Where("jenis_pembayaran_id = ? AND tahun_ajaran_id = ? AND siswa_id IN ?", req.JenisPembayaranId, semester.TahunAjaranID, siswaIDs).
		Pluck("siswa_id", &sudahAda)
	ada := map[uint64]bool{}
	for _, id := range sudahAda {
		ada[id] = true
	}

	baru := []models.PembayaranSiswa{}
	for _, id := range siswaIDs {
		if ada[id] {
			continue
		}
		baru = append(baru, models.PembayaranSiswa{
			SiswaId:           id,
			JenisPembayaranId: req.JenisPembayaranId,
			TahunAjaranId:     semester.TahunAjaranID,
			Nominal:           nominal,
			Status:            "belum_lunas",
			Keterangan:        req.Keterangan,
		})
	}
	if len(baru) > 0 {
		if err := config.DB.CreateInBatches(&baru, 100).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal membuat tagihan kelas", "error": err.Error(), "status": 500})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":  true,
		"message":  strconv.Itoa(len(baru)) + " tagihan dibuat, " + strconv.Itoa(len(siswaIDs)-len(baru)) + " siswa dilewati karena sudah punya tagihan",
		"dibuat":   len(baru),
		"dilewati": len(siswaIDs) - len(baru),
		"status":   201,
	})
}

type updatePembayaranRequest struct {
	Nominal    float64 `json:"nominal" binding:"required,gt=0"`
	Keterangan string  `json:"keterangan"`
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
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tagihan wajib diisi (lebih dari 0)", "status": 400})
		return
	}

	dibayar := totalDibayar(config.DB, pembayaran.Id)
	if req.Nominal+0.005 < dibayar {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nominal tagihan tidak boleh lebih kecil dari yang sudah dibayar", "status": 400})
		return
	}

	pembayaran.Nominal = req.Nominal
	pembayaran.Keterangan = req.Keterangan
	if err := config.DB.Save(&pembayaran).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memperbarui tagihan", "status": 500})
		return
	}
	sinkronStatusTagihan(config.DB, pembayaran.Id)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Tagihan berhasil diperbarui", "data": pembayaran, "status": 200})
}

func DeletePembayaran(c *gin.Context) {
	id, ok := parseIDParam(c, "ID pembayaran tidak valid")
	if !ok {
		return
	}

	var ada int64
	config.DB.Model(&models.PembayaranCicilan{}).Where("pembayaran_id = ?", id).Count(&ada)
	if ada > 0 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Tagihan sudah memiliki pembayaran. Batalkan pembayarannya lebih dulu.", "status": 409})
		return
	}

	var menunggu int64
	config.DB.Model(&models.PembayaranOnline{}).
		Where("pembayaran_id = ? AND status = ? AND expires_at > ?", id, "pending", time.Now()).
		Count(&menunggu)
	if menunggu > 0 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Siswa sedang melakukan pembayaran online untuk tagihan ini. Coba lagi setelah selesai atau kedaluwarsa.", "status": 409})
		return
	}

	result := config.DB.Where("id = ?", id).Delete(&models.PembayaranSiswa{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus tagihan", "status": 500})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tagihan tidak ditemukan", "status": 404})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Tagihan berhasil dihapus", "status": 200})
}
