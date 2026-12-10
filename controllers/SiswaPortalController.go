package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Portal siswa: siswa melihat data miliknya sendiri (role 4).
// Identitas selalu diambil dari sesi login, tidak pernah dari parameter.
//
//   GET /api/saya/ringkasan
//   GET /api/saya/jadwal
//   GET /api/saya/absensi?bulan=YYYY-MM
//   GET /api/saya/raport?semester_id=
//   GET /api/saya/pembayaran
// =====================================================================

// siswaSaya mengambil siswa yang sedang login beserta kelas aktifnya.
func siswaSaya(c *gin.Context) (models.Siswa, models.SiswaKelas, bool) {
	var siswa models.Siswa
	var sk models.SiswaKelas

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return siswa, sk, false
	}
	if user.StatusId != 4 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Halaman ini khusus siswa", "status": 403})
		return siswa, sk, false
	}
	if err := config.DB.Where("nis = ?", user.Username).First(&siswa).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Data siswa tidak ditemukan", "status": 404})
		return siswa, sk, false
	}
	if err := config.DB.
		Where("siswa_id = ? AND status = ?", siswa.Id, "aktif").
		Order("id DESC").
		First(&sk).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Anda belum terdaftar dalam kelas. Hubungi wali kelas atau admin.", "status": 404})
		return siswa, sk, false
	}
	return siswa, sk, true
}

type SayaAbsensiItem struct {
	Id          uint64    `json:"id"`
	AdaLampiran bool      `json:"ada_lampiran"`
	Tanggal    time.Time `json:"tanggal"`
	Kode       string    `json:"kode"`
	NamaStatus string    `json:"nama_status"`
	JamMasuk   *string   `json:"jam_masuk"`
	JamKeluar  *string   `json:"jam_keluar"`
	Keterangan *string   `json:"keterangan"`
}

type SayaAbsensiRingkas struct {
	Hadir     int `json:"hadir"` // termasuk yang terlambat
	Terlambat int `json:"terlambat"`
	Sakit     int `json:"sakit"`
	Izin  int `json:"izin"`
	Alpa  int `json:"alpa"`
	Total int `json:"total"`
}

// ambilAbsensiSaya mengambil absensi siswa pada semester (opsional dibatasi
// bulan). Hari Minggu dan hari libur tidak dihitung.
func ambilAbsensiSaya(siswaKelasID, semesterID uint64, awal, akhir *time.Time) ([]SayaAbsensiItem, SayaAbsensiRingkas, error) {
	items := []SayaAbsensiItem{}
	var ringkas SayaAbsensiRingkas

	q := config.DB.Table("absensi_siswa").
		Select(`absensi_siswa.id AS id,
			CASE WHEN absensi_siswa.lampiran IS NULL THEN 0 ELSE 1 END AS ada_lampiran,
			absensi_siswa.tanggal AS tanggal,
			status_kehadiran.kode AS kode,
			status_kehadiran.nama_status AS nama_status,
			absensi_siswa.jam_masuk AS jam_masuk,
			absensi_siswa.jam_keluar AS jam_keluar,
			absensi_siswa.keterangan AS keterangan`).
		Joins("JOIN status_kehadiran ON status_kehadiran.id = absensi_siswa.status_kehadiran_id").
		Where("absensi_siswa.siswa_kelas_id = ? AND absensi_siswa.semester_id = ?", siswaKelasID, semesterID).
		Where("absensi_siswa.tanggal NOT IN (SELECT tanggal FROM hari_libur)").
		Where(kondisiBukanMinggu("absensi_siswa.tanggal"))
	if awal != nil {
		q = q.Where("absensi_siswa.tanggal >= ?", *awal)
	}
	if akhir != nil {
		q = q.Where("absensi_siswa.tanggal < ?", *akhir)
	}
	if err := q.Order("absensi_siswa.tanggal DESC").Scan(&items).Error; err != nil {
		return nil, ringkas, err
	}

	for _, it := range items {
		switch it.Kode {
		case "H":
			ringkas.Hadir++
		case "T":
			ringkas.Hadir++
			ringkas.Terlambat++
		case "S":
			ringkas.Sakit++
		case "I":
			ringkas.Izin++
		case "A":
			ringkas.Alpa++
		}
		ringkas.Total++
	}
	return items, ringkas, nil
}

type SayaPembayaranRingkas struct {
	Lunas      int     `json:"lunas"`
	Cicil      int     `json:"cicil"`
	BelumLunas int     `json:"belum_lunas"`
	TotalBelum float64 `json:"total_belum_lunas"` // total sisa tagihan yang belum dibayar
}

func ambilPembayaranSaya(siswaID uint64) ([]PembayaranItem, SayaPembayaranRingkas, error) {
	data := []PembayaranItem{}
	var ringkas SayaPembayaranRingkas

	if err := config.DB.Table("pembayaran_siswa").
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
			`+sqlDibayar+` AS dibayar,
			pembayaran_siswa.status,
			COALESCE(pembayaran_siswa.keterangan, '') AS keterangan`).
		Joins("JOIN siswa ON siswa.id = pembayaran_siswa.siswa_id").
		Joins("JOIN jenis_pembayaran ON jenis_pembayaran.id = pembayaran_siswa.jenis_pembayaran_id").
		Joins("JOIN tahun_ajaran ON tahun_ajaran.id = pembayaran_siswa.tahun_ajaran_id").
		Where("pembayaran_siswa.siswa_id = ?", siswaID).
		Order("pembayaran_siswa.id DESC").
		Scan(&data).Error; err != nil {
		return nil, ringkas, err
	}

	lengkapiPembayaran(data)
	for _, p := range data {
		switch p.Status {
		case "lunas":
			ringkas.Lunas++
		case "cicil":
			ringkas.Cicil++
			ringkas.TotalBelum += p.Sisa
		default:
			ringkas.BelumLunas++
			ringkas.TotalBelum += p.Sisa
		}
	}
	return data, ringkas, nil
}

func GetSayaRingkasan(c *gin.Context) {
	siswa, sk, ok := siswaSaya(c)
	if !ok {
		return
	}

	var kelas models.Kelas
	config.DB.Where("id = ?", sk.KelasID).First(&kelas)

	semester, pesan := resolveSemester("")
	absensi := SayaAbsensiRingkas{}
	namaSemester := ""
	_, waliKelas := ambilPenandatangan(sk.KelasID, semester.Id)
	if pesan == "" {
		namaSemester = semester.NamaSemester
		if _, r, err := ambilAbsensiSaya(sk.ID, semester.Id, nil, nil); err == nil {
			absensi = r
		}
	}

	_, tagihan, _ := ambilPembayaranSaya(siswa.Id)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Ringkasan siswa berhasil ditampilkan",
		"data": gin.H{
			"nis":           siswa.Nis,
			"nama":          siswa.Nama,
			"image_profile": siswa.ImageProfile,
			"nama_kelas":    kelas.NamaKelas,
			"jurusan":       kelas.Jurusan,
			"wali_kelas":    waliKelas.Nama,
			"semester":      namaSemester,
			"absensi":       absensi,
			"pembayaran":    tagihan,
		},
		"status": 200,
	})
}

type SayaJadwalItem struct {
	Id         int64  `json:"id"`
	Hari       string `json:"hari"`
	JamMulai   string `json:"jam_mulai"`
	JamSelesai string `json:"jam_selesai"`
	NamaMapel  string `json:"nama_mapel"`
	NamaGuru   string `json:"nama_guru"`
}

var urutanHari = map[string]int{
	"senin": 1, "selasa": 2, "rabu": 3, "kamis": 4, "jumat": 5, "jum'at": 5, "sabtu": 6, "minggu": 7,
}

func GetSayaJadwal(c *gin.Context) {
	_, sk, ok := siswaSaya(c)
	if !ok {
		return
	}

	data := []SayaJadwalItem{}
	if err := config.DB.Table("jadwal_pelajaran").
		Select(`jadwal_pelajaran.id AS id,
			jadwal_pelajaran.hari AS hari,
			jadwal_pelajaran.jam_mulai AS jam_mulai,
			jadwal_pelajaran.jam_selesai AS jam_selesai,
			mata_pelajaran.nama AS nama_mapel,
			guru.nama AS nama_guru`).
		Joins("JOIN guru ON guru.id = jadwal_pelajaran.guru_id").
		Joins("JOIN mata_pelajaran ON mata_pelajaran.id = jadwal_pelajaran.mata_pelajaran_id").
		Where("jadwal_pelajaran.kelas_id = ? AND jadwal_pelajaran.tahun_ajaran_id = ?", sk.KelasID, sk.TahunAjaranID).
		Where("jadwal_pelajaran.deleted_at IS NULL").
		Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil jadwal", "error": err.Error(), "status": 500})
		return
	}

	sort.SliceStable(data, func(i, j int) bool {
		hi, hj := urutanHari[strings.ToLower(data[i].Hari)], urutanHari[strings.ToLower(data[j].Hari)]
		if hi != hj {
			return hi < hj
		}
		return data[i].JamMulai < data[j].JamMulai
	})

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Jadwal berhasil ditampilkan", "data": data, "status": 200})
}

func GetSayaAbsensi(c *gin.Context) {
	_, sk, ok := siswaSaya(c)
	if !ok {
		return
	}

	semester, pesan := resolveSemester(c.Query("semester_id"))
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	var awal, akhir *time.Time
	if bulan := c.Query("bulan"); bulan != "" {
		t, err := time.ParseInLocation("2006-01", bulan, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Bulan harus berformat YYYY-MM", "status": 400})
			return
		}
		berikut := t.AddDate(0, 1, 0)
		awal, akhir = &t, &berikut
	}

	items, ringkas, err := ambilAbsensiSaya(sk.ID, semester.Id, awal, akhir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil absensi", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Absensi berhasil ditampilkan",
		"data":     items,
		"ringkas":  ringkas,
		"semester": semester.NamaSemester,
		"status":   200,
	})
}

func GetSayaRaport(c *gin.Context) {
	siswa, sk, ok := siswaSaya(c)
	if !ok {
		return
	}

	semester, pesan := resolveSemester(c.Query("semester_id"))
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	kirimRaportSiswa(c, siswa.Id, sk.KelasID, semester, false)
}

func GetSayaPembayaran(c *gin.Context) {
	siswa, _, ok := siswaSaya(c)
	if !ok {
		return
	}

	data, ringkas, err := ambilPembayaranSaya(siswa.Id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil data pembayaran", "error": err.Error(), "status": 500})
		return
	}

	// Tautan pembayaran Midtrans yang masih berlaku, supaya siswa bisa melanjutkan.
	if len(data) > 0 {
		ids := make([]uint64, 0, len(data))
		for _, d := range data {
			ids = append(ids, d.Id)
		}
		var pending []models.PembayaranOnline
		config.DB.Where("pembayaran_id IN ? AND status = ? AND expires_at > ?", ids, "pending", time.Now()).
			Order("id ASC").Find(&pending)
		tautan := map[uint64]models.PembayaranOnline{}
		for _, p := range pending {
			tautan[p.PembayaranId] = p
		}
		for i := range data {
			if o, ada := tautan[data[i].Id]; ada {
				data[i].OnlineUrl = o.RedirectUrl
				data[i].OnlineOrderId = o.OrderId
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":        true,
		"message":        "Data pembayaran berhasil ditampilkan",
		"data":           data,
		"ringkas":        ringkas,
		"midtrans_aktif": midtransAktif(),
		"status":         200,
	})
}

// GetSayaProfil memberi data singkat siswa untuk header dan halaman akun.
func GetSayaProfil(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}
	if user.StatusId != 4 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Halaman ini khusus siswa", "status": 403})
		return
	}

	var siswa models.Siswa
	if err := config.DB.Where("nis = ?", user.Username).First(&siswa).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Data siswa tidak ditemukan", "status": 404})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"name":             user.Name,
			"email":            user.Email,
			"nis":              siswa.Nis,
			"jenis_kelamin":    siswa.JenisKelamin,
			"no_hp":            siswa.NoHp,
			"alamat":           siswa.Alamat,
			"image_profile":    siswa.ImageProfile,
			"status_user_name": "Siswa",
			"status_id":        user.StatusId,
		},
		"status": 200,
	})
}
