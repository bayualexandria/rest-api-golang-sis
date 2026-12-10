package routes

import (
	"backend-api/controllers"
	"backend-api/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutersAPI(app *gin.Engine) {
	// app.NoRoute(func(c *gin.Context) {
	// 	c.HTML(404, "404.html", gin.H{"message": "Halaman tidak ditemukan", "status": 404})
	// })

	route := app.Group("/api")
	{
		// Authentication Routes
		authRoute := route.Group("auth", middleware.RateLimit(30, time.Minute))
		authRoute.POST("/login-admin", controllers.LoginUserAdmin)
		authRoute.POST("/login", controllers.LoginUser)
		authRoute.POST("/login-siswa", controllers.LoginUser)
		authRoute.POST("/ppdb/login", controllers.LoginPPDB)
		authRoute.POST("/ppdb/register", controllers.RegisterPPDB)
		authRoute.GET("/verify/:email/:token", controllers.VerifyEmail)
		authRoute.POST("/forgot-password", controllers.ForgotPassword)
		authRoute.POST("/ppdb/forgot-password", controllers.ForgotPasswordPPDB)
		authRoute.GET("/ppdb/send-reset-password/:email/:token", controllers.SendResetPasswordPPDB)
		authRoute.GET("/send-reset-password/:email/:token", controllers.SendResetPassword)

		// Login Social Media Routes
		// (ID token Google diverifikasi di server; jangan kirim email/id lewat URL)
		authRoute.POST("/google/admin", controllers.LoginUserAdminSocialMedia)
		authRoute.POST("/google/siswa", controllers.LoginUserSiswaSocialMedia)

		// Endpoint Routes
		route.GET("/", controllers.HomeHandler)

		// Profile Sekolah
		route.GET("/profile-sekolah", controllers.ProfileSekolahHandler)
		// Absensi Siswa

		route.POST("/absensi", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.AddAbsensiSiswa)
		route.GET("/absensi/rekap", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetRekapAbsensi)
		route.GET("/absensi/harian", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.GetAbsensiHarian)
		route.POST("/absensi/manual", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.SetAbsensiManual)
		route.GET("/absensi/pengaturan", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetPengaturanAbsensi)
		route.PUT("/absensi/pengaturan", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdatePengaturanAbsensi)
		route.GET("/absensi/lampiran/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 4), controllers.GetLampiranAbsensi)
		route.GET("/absensi/status-hari", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetStatusHariAbsensi)
		route.GET("/hari-libur", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetHariLibur)
		route.POST("/hari-libur", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.AddHariLibur)
		route.DELETE("/hari-libur/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.DeleteHariLibur)

		// Personal Access Token
		route.DELETE("/access-token/:username", middleware.AuthMiddleware(), controllers.GetAccessToken)

		// =========================================================
		// ROUTES WITH MIDDLEWARE
		// =========================================================

		// Profile Sekolah
		route.PATCH("/profile-sekolah", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateProfileSekolahHandler)

		// Users
		user := route.Group("/user")
		user.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetUsers)
		user.GET("/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3, 4), controllers.GetUsersByUsername)
		user.GET("/:username/guru", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetUsersByNIP)
		user.GET("/:username/siswa", middleware.AuthMiddleware(), middleware.RoleMiddleware(4), controllers.GetUsersByNIS)
		user.PUT("/change-password/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3, 4), controllers.ChangePassword)
		user.GET("/:username/update-email-verified", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateEmailVerified)
		user.GET("/:username/update-email-verified-at", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateEmailVerifiedAt)

		// Siswa
		siswa := route.Group("/siswa")
		siswa.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetSiswa)
		siswa.GET("/search", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetSiswaSearch)
		siswa.GET("/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(4), controllers.GetDataByNIS)
		siswa.GET("/user/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetDataSiswaByNIS)
		siswa.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.AddSiswa)
		siswa.PATCH("/:nis", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 4), controllers.UpdateSiswa)
		siswa.PATCH("/:nis/status", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateStatusSiswa)
		route.GET("/status-siswa", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetStatusSiswa)
		siswa.DELETE("/:nis", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.DeleteSiswa)

		// Siswa Kelas
		siswaKelas := route.Group("/siswa-kelas")
		siswaKelas.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetSiswaKelas)
		siswaKelas.GET("/:nip/:kelas", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetSiswaKelasByNip)
		siswaKelas.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.AddSiswaKelas)
		siswaKelas.DELETE("/:id/:nip", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.DeleteSiswaKelas)

		// Ruang Kelas
		ruangKelas := route.Group("/ruang-kelas")
		ruangKelas.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.RuangKelas)
		ruangKelas.GET("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.RuangKelasById)
		ruangKelas.GET("/guru/:nip", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.RuangKelasByNip)
		ruangKelas.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.AddRuangKelas)
		ruangKelas.PATCH("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateRuangKelas)
		ruangKelas.DELETE("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.DeleteRuangKelas)

		// Mata Pelajaran
		mapel := route.Group("/mapel")
		mapel.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetDataAllMapel)
		mapel.GET("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetDataMapelById)
		mapel.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.InsertDataMapel)
		mapel.PATCH("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateDataMapel)

		// Jadwal Pelajaran
		jadwalMapel := route.Group("/jadwal-mapel")
		jadwalMapel.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetJadwalPelajaran)
		jadwalMapel.GET("/kelas/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetJadwalPelajaranByKelas)
		jadwalMapel.GET("/guru/:idGuru/mapel/:idMapel", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetJadwalPelajaranByGuruMapel)
		jadwalMapel.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.InsertJadwalPelajaran)
		jadwalMapel.PATCH("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.UpdateJadwalPelajaran)

		// Penilaian dan nilai siswa
		route.GET("/jenis-penilaian", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetJenisPenilaian)
		penilaian := route.Group("/penilaian")
		penilaian.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetPenilaian)
		penilaian.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.AddPenilaian)
		penilaian.GET("/mapel-saya", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetMapelSaya)
		penilaian.GET("/:id/nilai", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetNilaiPenilaian)
		penilaian.PUT("/:id/nilai", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.SaveNilaiPenilaian)
		penilaian.DELETE("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.DeletePenilaian)

		// Raport dan catatan perkembangan (admin dan wali kelas)
		raport := route.Group("/raport", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2))
		raport.GET("/kelas", controllers.GetRaportKelas)
		raport.GET("/siswa/:siswaId", controllers.GetRaportSiswa)
		route.POST("/catatan", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.AddCatatan)
		route.DELETE("/catatan/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2), controllers.DeleteCatatan)

		// Konten website: publik hanya membaca, admin mengelola
		route.GET("/public/konten", controllers.GetKontenPublik)
		konten := route.Group("/konten", middleware.AuthMiddleware(), middleware.RoleMiddleware(1))
		konten.POST("/", controllers.AddKonten)
		konten.PUT("/:id", controllers.UpdateKonten)
		konten.DELETE("/:id", controllers.DeleteKonten)

		// Notifikasi pembayaran dari Midtrans (diverifikasi lewat tanda tangan)
		route.POST("/midtrans/notification", controllers.MidtransNotification)

		// Portal siswa: data milik siswa yang sedang login
		saya := route.Group("/saya", middleware.AuthMiddleware(), middleware.RoleMiddleware(4))
		saya.GET("/profil", controllers.GetSayaProfil)
		saya.GET("/ringkasan", controllers.GetSayaRingkasan)
		saya.GET("/jadwal", controllers.GetSayaJadwal)
		saya.GET("/absensi", controllers.GetSayaAbsensi)
		saya.GET("/raport", controllers.GetSayaRaport)
		saya.GET("/pembayaran", controllers.GetSayaPembayaran)
		saya.POST("/absensi/izin", controllers.AjukanIzinSaya)
		saya.POST("/pembayaran/:id/online", controllers.BayarOnlineSaya)
		saya.POST("/pembayaran/online/:orderId/sinkron", controllers.SinkronOnlineSaya)

		// Pembayaran siswa (khusus admin)
		jenisPembayaran := route.Group("/jenis-pembayaran", middleware.AuthMiddleware(), middleware.RoleMiddleware(1))
		jenisPembayaran.GET("/", controllers.GetJenisPembayaran)
		jenisPembayaran.POST("/", controllers.AddJenisPembayaran)
		jenisPembayaran.PUT("/:id", controllers.UpdateJenisPembayaran)
		jenisPembayaran.DELETE("/:id", controllers.DeleteJenisPembayaran)
		pembayaran := route.Group("/pembayaran", middleware.AuthMiddleware(), middleware.RoleMiddleware(1))
		pembayaran.GET("/", controllers.GetPembayaran)
		pembayaran.POST("/", controllers.AddPembayaran)
		pembayaran.POST("/kelas", controllers.TagihanKelas)
		pembayaran.POST("/:id/bayar", controllers.BayarPembayaran)
		pembayaran.GET("/:id/cicilan", controllers.GetCicilanPembayaran)
		pembayaran.DELETE("/cicilan/:id", controllers.DeleteCicilanPembayaran)
		pembayaran.GET("/cicilan/:id/kuitansi", controllers.GetKuitansiCicilan)
		pembayaran.PUT("/:id", controllers.UpdatePembayaran)
		pembayaran.DELETE("/:id", controllers.DeletePembayaran)

		// Audit login (khusus admin)
		route.GET("/audit-login", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetAuditLogin)

		// Guru Mapel
		guruMapel := route.Group("/guru-mapel")
		guruMapel.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetAllGuruMapel)
		guruMapel.GET("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetDataGuruMapelById)
		guruMapel.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.AddGuruMapel)
		guruMapel.PATCH("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateGuruMapel)
		guruMapel.DELETE("/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.DeleteGuruMapel)

		// kelas
		kelas := route.Group("/kelas")
		kelas.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetKelas)

		// Daftar guru untuk website publik (tanpa data pribadi)
		route.GET("/public/guru", controllers.GetGuruPublic)

		// Guru
		guru := route.Group("/guru")
		guru.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3, 4), controllers.GetGuru)
		guru.GET("/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetDataGuruByNIP)
		guru.POST("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.AddGuru)
		guru.PATCH("/:nip", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.UpdateGuru)
		guru.DELETE("/:nip", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.DeleteGuru)

		// Semester
		semester := route.Group("/semester")
		semester.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetSemester)

		// Siswa PPDB
		siswaPPDB := route.Group("/siswa-ppdb")
		siswaPPDB.GET("/", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.GetDataCalonSiswa)
		siswaPPDB.GET("/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetDataPPDBSiswaByUsername)
		siswaPPDB.GET("/persyaratan/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetDokumenPersyaratanDataCalonSiswa)
		siswaPPDB.PATCH("/kelulusan/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateKelulusanPPDB)
		siswaPPDB.PUT("/pengaturan", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdatePengaturanPPDB)
		siswaPPDB.PATCH("/pendaftaran/:username", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.UpdateDataPendaftaran)

		// Trash Data
		trash := route.Group("/trash")
		trash.GET("/siswa", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetTrashSiswa)
		trash.GET("/siswa/restore-all", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.RestoreDataTrashAllSiswa)
		trash.GET("/siswa/restore/:nis", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.RestoreDataTrashSiswa)
		trash.GET("/guru", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.GetTrashGuru)
		trash.GET("/guru/restore-all", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.RestoreDataTrashAllGuru)
		trash.GET("/guru/restore/:nip", middleware.AuthMiddleware(), middleware.RoleMiddleware(1), controllers.RestoreDataTrashGuru)

		// PPDB
		ppdb := route.Group("/ppdb")
		// Calon Siswa
		ppdb.GET("/user/:username", middleware.AuthMiddlewarePPDB(), controllers.GetUserCalonSiswaByUsername)
		ppdb.GET("/data-siswa/:username", middleware.AuthMiddlewarePPDB(), controllers.GetDataCalonSiswaByUsername)
		ppdb.GET("/pendaftaran/:username", middleware.AuthMiddlewarePPDB(), controllers.GetDataPendaftaranByUsername)
		ppdb.GET("/dokumen-persyaratan/:username", middleware.AuthMiddlewarePPDB(), controllers.GetDokumenPersyaratanCalonSiswa)
		ppdb.POST("/formulir", middleware.AuthMiddlewarePPDB(), controllers.AddDataCalonSiswa)
		ppdb.GET("/pengaturan", controllers.GetPengaturanPPDB)
		// Pemriksa

		// Logout
		route.POST("/logout/:nis", middleware.AuthMiddleware(), middleware.RoleMiddleware(4), controllers.LogoutUserSiswa)
		route.POST("/logout-admin", middleware.AuthMiddleware(), middleware.RoleMiddleware(1, 2, 3), controllers.LogoutUserAdmin)
		route.POST("/ppdb/logout", middleware.AuthMiddlewarePPDB(), controllers.LogoutUserPPDB)
	}
}
