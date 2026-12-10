package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================================================
// Status siswa (Aktif, Tidak Aktif, Seleksi, Lulus, Dikeluarkan, Pindah)
//
//   GET   /api/status-siswa              daftar status (admin, wali kelas, guru)
//   PATCH /api/siswa/:nis/status         ubah status siswa (admin)
//         { "status_siswa_id": 1 }
//
// Status Tidak Aktif, Lulus, Dikeluarkan, dan Pindah menonaktifkan keanggotaan
// kelas siswa yang sedang berjalan sehingga tidak ikut absensi, tagihan kelas,
// dan raport. Untuk mengaktifkan kembali, masukkan siswa ke kelas lewat menu Kelas.
// =====================================================================

type statusSiswaItem struct {
	Id         uint64 `json:"id"`
	NamaStatus string `json:"nama_status"`
	Keterangan string `json:"keterangan"`
}

func GetStatusSiswa(c *gin.Context) {
	data := []statusSiswaItem{}
	if err := config.DB.Table("status_siswa").
		Select("id, nama_status, COALESCE(keterangan, '') AS keterangan").
		Order("id ASC").
		Scan(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengambil status siswa", "status": 500})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Status siswa berhasil ditampilkan", "data": data, "status": 200})
}

// statusNonaktifKelas adalah status yang mengeluarkan siswa dari kelas aktif.
var statusNonaktifKelas = map[uint64]bool{2: true, 4: true, 5: true, 6: true}

func UpdateStatusSiswa(c *gin.Context) {
	nis := c.Param("nis")

	var req struct {
		StatusSiswaId uint64 `json:"status_siswa_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Status siswa wajib dipilih", "status": 400})
		return
	}

	var jumlah int64
	config.DB.Table("status_siswa").Where("id = ?", req.StatusSiswaId).Count(&jumlah)
	if jumlah == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Status siswa tidak ditemukan", "status": 404})
		return
	}

	var siswa models.Siswa
	if err := config.DB.Where("nis = ?", nis).First(&siswa).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Siswa tidak ditemukan", "status": 404})
		return
	}

	if err := config.DB.Table("siswa").Where("id = ?", siswa.Id).
		Update("status_siswa_id", req.StatusSiswaId).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal mengubah status siswa", "status": 500})
		return
	}

	pesan := "Status siswa berhasil diperbarui"
	if statusNonaktifKelas[req.StatusSiswaId] {
		hasil := config.DB.Table("siswa_kelas").
			Where("siswa_id = ? AND status = ?", siswa.Id, "aktif").
			Update("status", "nonaktif")
		if hasil.Error == nil && hasil.RowsAffected > 0 {
			pesan += ". Keanggotaan kelas siswa dinonaktifkan"
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": pesan, "status": 200})
}
