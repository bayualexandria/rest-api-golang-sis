package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Raport
//
//   GET    /api/raport/kelas?kelas_id=&semester_id=            ringkasan dan peringkat satu kelas
//   GET    /api/raport/siswa/:siswaId?kelas_id=&semester_id=   raport lengkap satu siswa
//   POST   /api/catatan                                        tambah catatan perkembangan
//   DELETE /api/catatan/:id                                    hapus catatan perkembangan
//
// Akses: admin (role 1) untuk semua kelas, wali kelas (role 2) hanya untuk kelas
// yang diampunya (tabel wali_kelas). Guru mapel biasa tidak mengakses raport.
//
// Nilai akhir sebuah mapel = rata-rata semua nilai pada mapel tersebut.
// Rata-rata raport = rata-rata dari nilai akhir semua mapel yang sudah memiliki nilai.
// =====================================================================

func bulatkan2(v float64) float64 {
	return math.Round(v*100) / 100
}

// bolehAksesKelas: admin boleh semua; wali kelas hanya kelas aktif miliknya.
func bolehAksesKelas(user models.User, kelasID uint64) bool {
	if user.StatusId == 1 {
		return true
	}
	if user.StatusId != 2 {
		return false
	}
	var total int64
	config.DB.Table("wali_kelas").
		Where("guru_wali_id = ? AND kelas_id = ? AND status = ? AND deleted_at IS NULL", user.Username, kelasID, "aktif").
		Count(&total)
	return total > 0
}

// bolehAksesSiswa: wali kelas dari salah satu kelas aktif milik siswa tersebut, atau admin.
func bolehAksesSiswa(user models.User, siswaID uint64) bool {
	if user.StatusId == 1 {
		return true
	}
	var kelasIDs []uint64
	config.DB.Table("siswa_kelas").
		Where("siswa_id = ? AND status = ?", siswaID, "aktif").
		Pluck("kelas_id", &kelasIDs)
	for _, id := range kelasIDs {
		if bolehAksesKelas(user, id) {
			return true
		}
	}
	return false
}

// resolveSemester memuat semester dari query semester_id, default semester aktif.
func resolveSemester(semesterRaw string) (models.Semester, string) {
	var semester models.Semester
	if semesterRaw != "" {
		id, err := strconv.ParseUint(semesterRaw, 10, 64)
		if err != nil || id == 0 {
			return semester, "Parameter semester_id tidak valid"
		}
		if err := config.DB.Where("id = ?", id).First(&semester).Error; err != nil {
			return semester, "Semester tidak ditemukan"
		}
		return semester, ""
	}
	if err := config.DB.Where("is_active = ?", true).First(&semester).Error; err != nil {
		return semester, "Semester aktif tidak ditemukan"
	}
	return semester, ""
}

// ---------------------------------------------------------------------
// Agregasi nilai
// ---------------------------------------------------------------------

type nilaiAcc struct {
	sum float64
	n   int
}

func (a *nilaiAcc) tambah(v float64) {
	a.sum += v
	a.n++
}

func (a *nilaiAcc) rata() float64 {
	if a.n == 0 {
		return 0
	}
	return bulatkan2(a.sum / float64(a.n))
}

type mapelAcc struct {
	nama  string
	semua nilaiAcc
	jenis map[string]*nilaiAcc
}

type siswaAcc struct {
	siswaID uint64
	nis     int
	nama    string
	mapel   map[uint64]*mapelAcc
}

// rataRataRaport = rata-rata nilai akhir semua mapel yang sudah bernilai.
func (s *siswaAcc) rataRataRaport() float64 {
	if len(s.mapel) == 0 {
		return 0
	}
	total := 0.0
	for _, m := range s.mapel {
		total += m.semua.rata()
	}
	return bulatkan2(total / float64(len(s.mapel)))
}

type raportRow struct {
	SiswaId   uint64
	Nis       int
	Nama      string
	MapelId   *uint64
	NamaMapel *string
	KodeJenis *string
	Nilai     *float64
}

func kumpulNilaiKelas(kelasID uint64, semester models.Semester) ([]*siswaAcc, error) {
	rows := []raportRow{}

	err := config.DB.Table("siswa_kelas").
		Select(`siswa.id AS siswa_id,
			siswa.nis AS nis,
			siswa.nama AS nama,
			penilaian.mata_pelajaran_id AS mapel_id,
			mata_pelajaran.nama AS nama_mapel,
			jenis_penilaian.kode AS kode_jenis,
			nilai_siswa.nilai AS nilai`).
		Joins("JOIN siswa ON siswa.id = siswa_kelas.siswa_id").
		Joins("LEFT JOIN penilaian ON penilaian.kelas_id = siswa_kelas.kelas_id AND penilaian.semester_id = ?", semester.Id).
		Joins("LEFT JOIN nilai_siswa ON nilai_siswa.penilaian_id = penilaian.id AND nilai_siswa.siswa_id = siswa.id").
		Joins("LEFT JOIN mata_pelajaran ON mata_pelajaran.id = penilaian.mata_pelajaran_id").
		Joins("LEFT JOIN jenis_penilaian ON jenis_penilaian.id = penilaian.jenis_penilaian_id").
		Where("siswa_kelas.kelas_id = ?", kelasID).
		Where("siswa_kelas.tahun_ajaran_id = ?", semester.TahunAjaranID).
		Where("siswa_kelas.status = ?", "aktif").
		Where("siswa.deleted_at IS NULL").
		Order("siswa.nama ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	urut := []*siswaAcc{}
	index := map[uint64]*siswaAcc{}

	for _, r := range rows {
		s, ada := index[r.SiswaId]
		if !ada {
			s = &siswaAcc{siswaID: r.SiswaId, nis: r.Nis, nama: r.Nama, mapel: map[uint64]*mapelAcc{}}
			index[r.SiswaId] = s
			urut = append(urut, s)
		}

		if r.MapelId == nil || r.Nilai == nil {
			continue
		}

		m, adaMapel := s.mapel[*r.MapelId]
		if !adaMapel {
			nama := ""
			if r.NamaMapel != nil {
				nama = *r.NamaMapel
			}
			m = &mapelAcc{nama: nama, jenis: map[string]*nilaiAcc{}}
			s.mapel[*r.MapelId] = m
		}

		m.semua.tambah(*r.Nilai)

		kode := "-"
		if r.KodeJenis != nil {
			kode = *r.KodeJenis
		}
		j, adaJenis := m.jenis[kode]
		if !adaJenis {
			j = &nilaiAcc{}
			m.jenis[kode] = j
		}
		j.tambah(*r.Nilai)
	}

	return urut, nil
}

// parseKelasSemesterAkses membaca kelas_id dan semester_id, lalu memeriksa hak akses.
func parseKelasSemesterAkses(c *gin.Context) (uint64, models.Semester, bool) {
	var semester models.Semester

	kelasID, err := strconv.ParseUint(c.Query("kelas_id"), 10, 64)
	if err != nil || kelasID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Parameter kelas_id wajib diisi", "status": 400})
		return 0, semester, false
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return 0, semester, false
	}
	if !bolehAksesKelas(user, kelasID) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda tidak memiliki akses ke raport kelas ini", "status": 403})
		return 0, semester, false
	}

	semester, pesan := resolveSemester(c.Query("semester_id"))
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return 0, semester, false
	}

	return kelasID, semester, true
}

// ---------------------------------------------------------------------
// Ringkasan kelas
// ---------------------------------------------------------------------

type RaportKelasItem struct {
	Peringkat  int     `json:"peringkat"`
	SiswaId    uint64  `json:"siswa_id"`
	Nis        int     `json:"nis"`
	Nama       string  `json:"nama"`
	RataRata   float64 `json:"rata_rata"`
	Predikat   string  `json:"predikat"`
	JumlahMapel int    `json:"jumlah_mapel"`
}

func GetRaportKelas(c *gin.Context) {
	kelasID, semester, ok := parseKelasSemesterAkses(c)
	if !ok {
		return
	}

	kumpulan, err := kumpulNilaiKelas(kelasID, semester)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghitung raport kelas", "error": err.Error(), "status": 500})
		return
	}

	data := make([]RaportKelasItem, 0, len(kumpulan))
	for _, s := range kumpulan {
		rata := s.rataRataRaport()
		item := RaportKelasItem{
			SiswaId:     s.siswaID,
			Nis:         s.nis,
			Nama:        s.nama,
			RataRata:    rata,
			JumlahMapel: len(s.mapel),
		}
		if len(s.mapel) > 0 {
			item.Predikat = predikatNilai(rata)
		}
		data = append(data, item)
	}

	// Peringkat: rata-rata tertinggi di atas, nilai sama = peringkat sama
	sort.SliceStable(data, func(i, j int) bool { return data[i].RataRata > data[j].RataRata })
	for i := range data {
		if i > 0 && data[i].RataRata == data[i-1].RataRata {
			data[i].Peringkat = data[i-1].Peringkat
		} else {
			data[i].Peringkat = i + 1
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Raport kelas berhasil ditampilkan",
		"data":          data,
		"total":         len(data),
		"semester_id":   semester.Id,
		"nama_semester": semester.NamaSemester,
		"status":        200,
	})
}

// ---------------------------------------------------------------------
// Raport satu siswa
// ---------------------------------------------------------------------

type RaportMapelItem struct {
	MataPelajaranId uint64             `json:"mata_pelajaran_id"`
	NamaMapel       string             `json:"nama_mapel"`
	PerJenis        map[string]float64 `json:"per_jenis"`
	NilaiAkhir      float64            `json:"nilai_akhir"`
	Predikat        string             `json:"predikat"`
}

type KehadiranRaport struct {
	Hadir int `json:"hadir"` // termasuk yang terlambat
	Terlambat int `json:"terlambat"`
	Sakit int `json:"sakit"`
	Izin  int `json:"izin"`
	Alpa  int `json:"alpa"`
}

type CatatanItem struct {
	Id       uint64    `json:"id"`
	Tanggal  time.Time `json:"tanggal"`
	Kategori string    `json:"kategori"`
	Catatan  string    `json:"catatan"`
	NamaGuru string    `json:"nama_guru"`
	GuruId   uint64    `json:"guru_id"`
}

func GetRaportSiswa(c *gin.Context) {
	siswaID, err := strconv.ParseUint(c.Param("siswaId"), 10, 64)
	if err != nil || siswaID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "ID siswa tidak valid", "status": 400})
		return
	}

	kelasID, semester, ok := parseKelasSemesterAkses(c)
	if !ok {
		return
	}

	kirimRaportSiswa(c, siswaID, kelasID, semester, true)
}

// kirimRaportSiswa menghitung dan mengirim raport satu siswa. Catatan
// perkembangan (catatan internal guru) hanya ikut bila sertakanCatatan true.
func kirimRaportSiswa(c *gin.Context, siswaID, kelasID uint64, semester models.Semester, sertakanCatatan bool) {
	kumpulan, errKumpul := kumpulNilaiKelas(kelasID, semester)
	if errKumpul != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghitung raport", "error": errKumpul.Error(), "status": 500})
		return
	}

	var target *siswaAcc
	for _, s := range kumpulan {
		if s.siswaID == siswaID {
			target = s
			break
		}
	}
	if target == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Siswa tidak terdaftar di kelas ini pada tahun ajaran tersebut", "status": 404})
		return
	}

	// Nilai per mapel
	mapel := make([]RaportMapelItem, 0, len(target.mapel))
	for id, m := range target.mapel {
		perJenis := map[string]float64{}
		for kode, acc := range m.jenis {
			perJenis[kode] = acc.rata()
		}
		akhir := m.semua.rata()
		mapel = append(mapel, RaportMapelItem{
			MataPelajaranId: id,
			NamaMapel:       m.nama,
			PerJenis:        perJenis,
			NilaiAkhir:      akhir,
			Predikat:        predikatNilai(akhir),
		})
	}
	sort.Slice(mapel, func(i, j int) bool { return mapel[i].NamaMapel < mapel[j].NamaMapel })

	// Peringkat siswa dalam kelas
	rata := target.rataRataRaport()
	peringkat := 1
	for _, s := range kumpulan {
		if s.siswaID != siswaID && s.rataRataRaport() > rata {
			peringkat++
		}
	}

	// Kehadiran selama semester
	var kehadiran KehadiranRaport
	config.DB.Table("absensi_siswa").
		Select(`COALESCE(SUM(CASE WHEN status_kehadiran.kode IN ('H', 'T') THEN 1 ELSE 0 END), 0) AS hadir,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'T' THEN 1 ELSE 0 END), 0) AS terlambat,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'S' THEN 1 ELSE 0 END), 0) AS sakit,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'I' THEN 1 ELSE 0 END), 0) AS izin,
			COALESCE(SUM(CASE WHEN status_kehadiran.kode = 'A' THEN 1 ELSE 0 END), 0) AS alpa`).
		Joins("JOIN siswa_kelas ON siswa_kelas.id = absensi_siswa.siswa_kelas_id").
		Joins("JOIN status_kehadiran ON status_kehadiran.id = absensi_siswa.status_kehadiran_id").
		Where("siswa_kelas.siswa_id = ? AND siswa_kelas.kelas_id = ? AND absensi_siswa.semester_id = ?", siswaID, kelasID, semester.Id).
		Where("absensi_siswa.tanggal NOT IN (SELECT tanggal FROM hari_libur)").
		Where(kondisiBukanMinggu("absensi_siswa.tanggal")).
		Scan(&kehadiran)

	// Catatan perkembangan
	catatan := []CatatanItem{}
	config.DB.Table("catatan_perkembangan").
		Select(`catatan_perkembangan.id,
			catatan_perkembangan.tanggal,
			COALESCE(catatan_perkembangan.kategori, '') AS kategori,
			catatan_perkembangan.catatan,
			guru.nama AS nama_guru,
			catatan_perkembangan.guru_id`).
		Joins("JOIN guru ON guru.id = catatan_perkembangan.guru_id").
		Where("catatan_perkembangan.siswa_id = ? AND catatan_perkembangan.semester_id = ?", siswaID, semester.Id).
		Order("catatan_perkembangan.tanggal DESC, catatan_perkembangan.id DESC").
		Scan(&catatan)

	if !sertakanCatatan {
		catatan = []CatatanItem{}
	}

	predikat := ""
	if len(mapel) > 0 {
		predikat = predikatNilai(rata)
	}

	kepalaSekolah, waliKelas := ambilPenandatangan(kelasID, semester.Id)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Raport siswa berhasil ditampilkan",
		"data": gin.H{
			"siswa_id":      target.siswaID,
			"nis":           target.nis,
			"nama":          target.nama,
			"semester_id":   semester.Id,
			"nama_semester": semester.NamaSemester,
			"mapel":         mapel,
			"rata_rata":     rata,
			"predikat":      predikat,
			"peringkat":     peringkat,
			"jumlah_siswa":  len(kumpulan),
			"kehadiran":     kehadiran,
			"catatan":       catatan,
			"penandatangan": gin.H{
				"kepala_sekolah": kepalaSekolah,
				"wali_kelas":     waliKelas,
			},
		},
		"status": 200,
	})
}

// ---------------------------------------------------------------------
// Penandatangan raport (kepala sekolah dan wali kelas)
// ---------------------------------------------------------------------

type PenandatanganRaport struct {
	Nama string `json:"nama"`
	Nip  string `json:"nip"`
}

type penandatanganRow struct {
	Nama string
	Nip  int
}

func (r penandatanganRow) hasil() PenandatanganRaport {
	nip := ""
	if r.Nip != 0 {
		nip = strconv.Itoa(r.Nip)
	}
	return PenandatanganRaport{Nama: r.Nama, Nip: nip}
}

// ambilPenandatangan mengambil kepala sekolah (guru berstatus "Kepala Sekolah",
// status_guru_id = 1) dan wali kelas aktif untuk kelas tersebut. Wali kelas
// pada semester yang dipilih diutamakan; bila tidak ada, dipakai wali kelas
// aktif lain pada kelas itu. Data yang tidak ditemukan dikembalikan kosong.
func ambilPenandatangan(kelasID, semesterID uint64) (kepalaSekolah, waliKelas PenandatanganRaport) {
	var kepsek penandatanganRow
	config.DB.Table("guru").
		Select("guru.nama AS nama, guru.nip AS nip").
		Where("guru.status_guru_id = ? AND guru.deleted_at IS NULL", 1).
		Order("guru.id ASC").
		Limit(1).
		Scan(&kepsek)
	kepalaSekolah = kepsek.hasil()

	cari := func(denganSemester bool) penandatanganRow {
		var row penandatanganRow
		q := config.DB.Table("wali_kelas").
			Select("guru.nama AS nama, guru.nip AS nip").
			Joins("JOIN guru ON guru.nip = wali_kelas.guru_wali_id AND guru.deleted_at IS NULL").
			Where("wali_kelas.kelas_id = ? AND wali_kelas.status = ? AND wali_kelas.deleted_at IS NULL", kelasID, "aktif")
		if denganSemester {
			q = q.Where("wali_kelas.semester_id = ?", semesterID)
		}
		q.Order("wali_kelas.id DESC").Limit(1).Scan(&row)
		return row
	}
	wali := cari(true)
	if wali.Nama == "" {
		wali = cari(false)
	}
	waliKelas = wali.hasil()
	return
}

// ---------------------------------------------------------------------
// Catatan perkembangan
// ---------------------------------------------------------------------

type addCatatanRequest struct {
	SiswaId    uint64 `json:"siswa_id" binding:"required"`
	SemesterId uint64 `json:"semester_id"`
	Tanggal    string `json:"tanggal" binding:"required"`
	Kategori   string `json:"kategori"`
	Catatan    string `json:"catatan" binding:"required"`
}

func AddCatatan(c *gin.Context) {
	var req addCatatanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Data catatan belum lengkap", "status": 400})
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

	if !bolehAksesSiswa(user, req.SiswaId) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Anda bukan wali kelas siswa ini", "status": 403})
		return
	}

	guruID, found := guruIDFromUser(user)
	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Akun ini tidak terdaftar sebagai guru, catatan tidak dapat dibuat", "status": 400})
		return
	}

	semester, pesan := resolveSemester(func() string {
		if req.SemesterId == 0 {
			return ""
		}
		return strconv.FormatUint(req.SemesterId, 10)
	}())
	if pesan != "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": pesan, "status": 404})
		return
	}

	catatan := models.CatatanPerkembangan{
		SiswaId:    req.SiswaId,
		GuruId:     guruID,
		SemesterId: semester.Id,
		Tanggal:    tanggal,
		Kategori:   req.Kategori,
		Catatan:    req.Catatan,
	}
	if err := config.DB.Create(&catatan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan catatan", "error": err.Error(), "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Catatan berhasil ditambahkan", "data": catatan, "status": 201})
}

func DeleteCatatan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "ID catatan tidak valid", "status": 400})
		return
	}

	var catatan models.CatatanPerkembangan
	if err := config.DB.Where("id = ?", id).First(&catatan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Catatan tidak ditemukan", "status": 404})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized!", "status": 401})
		return
	}

	if user.StatusId != 1 {
		guruID, found := guruIDFromUser(user)
		if !found || guruID != catatan.GuruId {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Catatan ini bukan milik Anda", "status": 403})
			return
		}
	}

	if err := config.DB.Where("id = ?", catatan.Id).Delete(&models.CatatanPerkembangan{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus catatan", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Catatan berhasil dihapus", "status": 200})
}
