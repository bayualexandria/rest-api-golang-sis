package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Penilaian & nilai siswa
//
//   GET    /api/jenis-penilaian            daftar jenis penilaian (PH, PTS, PAS, ...)
//   GET    /api/penilaian/                 daftar penilaian (filter kelas_id, mata_pelajaran_id, semester_id)
//   POST   /api/penilaian/                 buat penilaian baru
//   GET    /api/penilaian/:id/nilai        daftar siswa beserta nilainya
//   PUT    /api/penilaian/:id/nilai        simpan nilai (upsert)
//   DELETE /api/penilaian/:id              hapus penilaian beserta nilainya
//
// Admin (role 1) dapat mengelola semua penilaian. Guru dan wali kelas
// (role 2, 3) hanya penilaian miliknya sendiri.
// =====================================================================

// predikatNilai mengubah nilai angka menjadi predikat huruf.
func predikatNilai(n float64) string {
	switch {
	case n >= 90:
		return "A"
	case n >= 80:
		return "B"
	case n >= 70:
		return "C"
	case n >= 60:
		return "D"
	default:
		return "E"
	}
}

func currentUser(c *gin.Context) (models.User, bool) {
	data, exists := c.Get("user")
	if !exists {
		return models.User{}, false
	}
	user, ok := data.(models.User)
	return user, ok
}

// guruIDFromUser mencari id tabel guru milik user yang login (username = NIP).
func guruIDFromUser(user models.User) (uint64, bool) {
	var guru models.Guru
	if err := config.DB.Where("nip = ?", user.Username).First(&guru).Error; err != nil {
		return 0, false
	}
	return guru.Id, true
}

func rowExists(table string, id uint64) bool {
	var total int64
	config.DB.Table(table).Where("id = ?", id).Count(&total)
	return total > 0
}

// loadPenilaianForUser memuat penilaian dari :id dan memastikan user berhak mengaksesnya.
// Bila gagal, respons error sudah dikirim dan ok bernilai false.
func loadPenilaianForUser(c *gin.Context) (models.Penilaian, bool) {
	var penilaian models.Penilaian

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "ID penilaian tidak valid", "status": 400})
		return penilaian, false
	}

	if err := config.DB.Where("id = ?", id).First(&penilaian).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Penilaian tidak ditemukan", "status": 404})
		return penilaian, false
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return penilaian, false
	}

	if user.StatusId != 1 {
		guruID, found := guruIDFromUser(user)
		if !found || guruID != penilaian.GuruId {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Penilaian ini bukan milik Anda", "status": 403})
			return penilaian, false
		}
	}

	return penilaian, true
}

// ---------------------------------------------------------------------
// Jenis penilaian
// ---------------------------------------------------------------------

type JenisPenilaianItem struct {
	Id   uint64 `json:"id"`
	Nama string `json:"nama"`
	Kode string `json:"kode"`
}

func GetJenisPenilaian(c *gin.Context) {
	data := []JenisPenilaianItem{}

	if err := config.DB.Table("jenis_penilaian").
		Select("id, nama, kode").
		Order("id ASC").
		Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil jenis penilaian", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Jenis penilaian berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

// ---------------------------------------------------------------------
// Daftar penilaian
// ---------------------------------------------------------------------

type PenilaianItem struct {
	Id               uint64    `json:"id"`
	KelasId          uint64    `json:"kelas_id"`
	NamaKelas        string    `json:"nama_kelas"`
	Jurusan          string    `json:"jurusan"`
	MataPelajaranId  uint64    `json:"mata_pelajaran_id"`
	NamaMapel        string    `json:"nama_mapel"`
	GuruId           uint64    `json:"guru_id"`
	NamaGuru         string    `json:"nama_guru"`
	JenisPenilaianId uint64    `json:"jenis_penilaian_id"`
	NamaJenis        string    `json:"nama_jenis_penilaian"`
	KodeJenis        string    `json:"kode_jenis_penilaian"`
	SemesterId       uint64    `json:"semester_id"`
	NamaPenilaian    string    `json:"nama_penilaian"`
	Tanggal          time.Time `json:"tanggal"`
	JumlahNilai      int       `json:"jumlah_nilai"`
}

func GetPenilaian(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}

	query := config.DB.Table("penilaian").
		Select(`penilaian.id,
			penilaian.kelas_id,
			kelas.nama_kelas AS nama_kelas,
			kelas.jurusan AS jurusan,
			penilaian.mata_pelajaran_id,
			mata_pelajaran.nama AS nama_mapel,
			penilaian.guru_id,
			guru.nama AS nama_guru,
			penilaian.jenis_penilaian_id,
			jenis_penilaian.nama AS nama_jenis,
			jenis_penilaian.kode AS kode_jenis,
			penilaian.semester_id,
			penilaian.nama_penilaian,
			penilaian.tanggal,
			(SELECT COUNT(*) FROM nilai_siswa
				WHERE nilai_siswa.penilaian_id = penilaian.id
				AND nilai_siswa.nilai IS NOT NULL) AS jumlah_nilai`).
		Joins("JOIN kelas ON kelas.id = penilaian.kelas_id").
		Joins("JOIN mata_pelajaran ON mata_pelajaran.id = penilaian.mata_pelajaran_id").
		Joins("JOIN guru ON guru.id = penilaian.guru_id").
		Joins("JOIN jenis_penilaian ON jenis_penilaian.id = penilaian.jenis_penilaian_id")

	// Guru dan wali kelas hanya melihat penilaian miliknya
	if user.StatusId != 1 {
		guruID, found := guruIDFromUser(user)
		if !found {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Akun ini tidak terdaftar sebagai guru", "status": 403})
			return
		}
		query = query.Where("penilaian.guru_id = ?", guruID)
	}

	if v := c.Query("kelas_id"); v != "" {
		query = query.Where("penilaian.kelas_id = ?", v)
	}
	if v := c.Query("mata_pelajaran_id"); v != "" {
		query = query.Where("penilaian.mata_pelajaran_id = ?", v)
	}
	if v := c.Query("semester_id"); v != "" {
		query = query.Where("penilaian.semester_id = ?", v)
	}

	data := []PenilaianItem{}
	if err := query.Order("penilaian.tanggal DESC, penilaian.id DESC").Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil data penilaian", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Data penilaian berhasil ditampilkan", "data": data, "total": len(data), "status": 200})
}

// ---------------------------------------------------------------------
// Tambah penilaian
// ---------------------------------------------------------------------

type addPenilaianRequest struct {
	KelasId          uint64 `json:"kelas_id" binding:"required"`
	MataPelajaranId  uint64 `json:"mata_pelajaran_id" binding:"required"`
	GuruId           uint64 `json:"guru_id"`
	JenisPenilaianId uint64 `json:"jenis_penilaian_id" binding:"required"`
	SemesterId       uint64 `json:"semester_id"`
	NamaPenilaian    string `json:"nama_penilaian" binding:"required"`
	Tanggal          string `json:"tanggal" binding:"required"`
}

func AddPenilaian(c *gin.Context) {
	var req addPenilaianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Data penilaian belum lengkap", "status": 400})
		return
	}

	tanggal, err := time.ParseInLocation("2006-01-02", req.Tanggal, time.Now().Location())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Format tanggal harus YYYY-MM-DD", "status": 400})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}

	// Tentukan guru pemilik penilaian
	var guruID uint64
	if user.StatusId == 1 {
		guruID = req.GuruId
		if guruID == 0 {
			guruID, _ = guruIDFromUser(user)
		}
		if guruID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "guru_id wajib diisi (akun admin tidak terdaftar sebagai guru)", "status": 400})
			return
		}
	} else {
		var found bool
		guruID, found = guruIDFromUser(user)
		if !found {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Akun ini tidak terdaftar sebagai guru", "status": 403})
			return
		}
	}

	// Tentukan semester (default: semester aktif)
	var semester models.Semester
	if req.SemesterId != 0 {
		if err := config.DB.Where("id = ?", req.SemesterId).First(&semester).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Semester tidak ditemukan", "status": 404})
			return
		}
	} else {
		if err := config.DB.Where("is_active = ?", true).First(&semester).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Semester aktif tidak ditemukan", "status": 404})
			return
		}
	}

	if !rowExists("kelas", req.KelasId) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Kelas tidak ditemukan", "status": 404})
		return
	}
	if !rowExists("mata_pelajaran", req.MataPelajaranId) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Mata pelajaran tidak ditemukan", "status": 404})
		return
	}
	if !rowExists("jenis_penilaian", req.JenisPenilaianId) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Jenis penilaian tidak ditemukan", "status": 404})
		return
	}

	// Non-admin hanya boleh menilai mapel yang diampunya pada tahun ajaran tersebut
	if user.StatusId != 1 {
		var total int64
		config.DB.Table("guru_mata_pelajaran").
			Where("guru_id = ? AND mata_pelajaran_id = ? AND tahun_ajaran_id = ?", guruID, req.MataPelajaranId, semester.TahunAjaranID).
			Count(&total)
		if total == 0 {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda tidak mengampu mata pelajaran ini pada tahun ajaran tersebut", "status": 403})
			return
		}
	}

	penilaian := models.Penilaian{
		KelasId:          req.KelasId,
		MataPelajaranId:  req.MataPelajaranId,
		GuruId:           guruID,
		JenisPenilaianId: req.JenisPenilaianId,
		SemesterId:       semester.Id,
		NamaPenilaian:    req.NamaPenilaian,
		Tanggal:          tanggal,
	}

	if err := config.DB.Create(&penilaian).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan penilaian", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Penilaian berhasil dibuat", "data": penilaian, "status": 201})
}

// ---------------------------------------------------------------------
// Nilai per penilaian
// ---------------------------------------------------------------------

type NilaiSiswaItem struct {
	SiswaId  uint64   `json:"siswa_id"`
	Nis      int      `json:"nis"`
	Nama     string   `json:"nama"`
	Nilai    *float64 `json:"nilai"`
	Predikat string   `json:"predikat"`
	Catatan  string   `json:"catatan"`
}

func GetNilaiPenilaian(c *gin.Context) {
	penilaian, ok := loadPenilaianForUser(c)
	if !ok {
		return
	}

	var semester models.Semester
	if err := config.DB.Where("id = ?", penilaian.SemesterId).First(&semester).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Semester penilaian tidak ditemukan", "status": 500})
		return
	}

	data := []NilaiSiswaItem{}
	err := config.DB.Table("siswa_kelas").
		Select(`siswa.id AS siswa_id,
			siswa.nis AS nis,
			siswa.nama AS nama,
			nilai_siswa.nilai AS nilai,
			COALESCE(nilai_siswa.predikat, '') AS predikat,
			COALESCE(nilai_siswa.catatan, '') AS catatan`).
		Joins("JOIN siswa ON siswa.id = siswa_kelas.siswa_id").
		Joins("LEFT JOIN nilai_siswa ON nilai_siswa.siswa_id = siswa.id AND nilai_siswa.penilaian_id = ?", penilaian.Id).
		Where("siswa_kelas.kelas_id = ?", penilaian.KelasId).
		Where("siswa_kelas.tahun_ajaran_id = ?", semester.TahunAjaranID).
		Where("siswa_kelas.status = ?", "aktif").
		Where("siswa.deleted_at IS NULL").
		Order("siswa.nama ASC").
		Scan(&data).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil nilai siswa", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Nilai siswa berhasil ditampilkan",
		"data":    data,
		"total":   len(data),
		"status":  200,
	})
}

type nilaiInput struct {
	SiswaId uint64   `json:"siswa_id"`
	Nilai   *float64 `json:"nilai"`
	Catatan string   `json:"catatan"`
}

type saveNilaiRequest struct {
	Nilai []nilaiInput `json:"nilai" binding:"required"`
}

func SaveNilaiPenilaian(c *gin.Context) {
	penilaian, ok := loadPenilaianForUser(c)
	if !ok {
		return
	}

	var req saveNilaiRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Nilai) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Data nilai wajib dikirim", "status": 400})
		return
	}

	var semester models.Semester
	if err := config.DB.Where("id = ?", penilaian.SemesterId).First(&semester).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Semester penilaian tidak ditemukan", "status": 500})
		return
	}

	// Siswa yang sah = siswa aktif di kelas penilaian pada tahun ajaran terkait
	var siswaIDs []uint64
	if err := config.DB.Table("siswa_kelas").
		Where("kelas_id = ? AND tahun_ajaran_id = ? AND status = ?", penilaian.KelasId, semester.TahunAjaranID, "aktif").
		Pluck("siswa_id", &siswaIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal memeriksa daftar siswa", "status": 500})
		return
	}
	sah := make(map[uint64]bool, len(siswaIDs))
	for _, id := range siswaIDs {
		sah[id] = true
	}

	// Validasi semua input sebelum ada yang disimpan
	for _, item := range req.Nilai {
		if !sah[item.SiswaId] {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": fmt.Sprintf("Siswa dengan id %d bukan anggota kelas ini", item.SiswaId), "status": 400})
			return
		}
		if item.Nilai != nil && (*item.Nilai < 0 || *item.Nilai > 100) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nilai harus antara 0 dan 100", "status": 400})
			return
		}
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Nilai {
			var row models.NilaiSiswa

			errFind := tx.Where("penilaian_id = ? AND siswa_id = ?", penilaian.Id, item.SiswaId).First(&row).Error
			if errFind != nil && !errors.Is(errFind, gorm.ErrRecordNotFound) {
				return errFind
			}

			row.PenilaianId = penilaian.Id
			row.SiswaId = item.SiswaId
			row.Nilai = item.Nilai
			row.Catatan = item.Catatan
			if item.Nilai != nil {
				row.Predikat = predikatNilai(*item.Nilai)
			} else {
				row.Predikat = ""
			}

			if err := tx.Save(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan nilai", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Nilai berhasil disimpan", "total": len(req.Nilai), "status": 200})
}

func DeletePenilaian(c *gin.Context) {
	penilaian, ok := loadPenilaianForUser(c)
	if !ok {
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("penilaian_id = ?", penilaian.Id).Delete(&models.NilaiSiswa{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", penilaian.Id).Delete(&models.Penilaian{}).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus penilaian", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Penilaian berhasil dihapus", "status": 200})
}

// ---------------------------------------------------------------------
// Mapel milik guru yang login
// ---------------------------------------------------------------------

type MapelSayaItem struct {
	Id   uint64 `json:"id"`
	Nama string `json:"nama"`
	Kode string `json:"kode"`
}

// GetMapelSaya mengembalikan mata pelajaran yang diampu guru yang login pada tahun ajaran
// semester terpilih (tabel guru_mata_pelajaran). Untuk admin dikembalikan semua mapel.
//
// GET /api/penilaian/mapel-saya[?semester_id=]
func GetMapelSaya(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}

	semester, pesan := resolveSemester(c.Query("semester_id"))
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	data := []MapelSayaItem{}
	var err error

	if user.StatusId == 1 {
		err = config.DB.Table("mata_pelajaran").
			Select("id, nama, COALESCE(kode, '') AS kode").
			Order("nama ASC").
			Scan(&data).Error
	} else {
		guruID, found := guruIDFromUser(user)
		if !found {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Akun ini tidak terdaftar sebagai guru", "status": 403})
			return
		}

		err = config.DB.Table("guru_mata_pelajaran").
			Select("mata_pelajaran.id AS id, mata_pelajaran.nama AS nama, COALESCE(mata_pelajaran.kode, '') AS kode").
			Joins("JOIN mata_pelajaran ON mata_pelajaran.id = guru_mata_pelajaran.mata_pelajaran_id").
			Where("guru_mata_pelajaran.guru_id = ? AND guru_mata_pelajaran.tahun_ajaran_id = ?", guruID, semester.TahunAjaranID).
			Group("mata_pelajaran.id, mata_pelajaran.nama, mata_pelajaran.kode").
			Order("mata_pelajaran.nama ASC").
			Scan(&data).Error
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil mata pelajaran", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"message":     "Mata pelajaran berhasil ditampilkan",
		"data":        data,
		"total":       len(data),
		"semester_id": semester.Id,
		"status":      200,
	})
}
