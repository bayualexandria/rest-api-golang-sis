## Rest Full API Sistem Informasi Siswa Via Golang

Aplikasi ini menggunakan HttpOnly untuk akses token authentication nya, tanpa perlu set cookie di front end. Untuk front end saya menggunakan React [link react](https://github.com/bayualexandria/sis-react).
Dan untuk mobile app nya saya menggunakan Flutter [link flutter](https://github.com/bayualexandria/flutter-sis-getx)

### Fitur 
* Authentication Token HTTPOnly(Login/Logout)
* Authentication melalui social media gmail
* Data Guru/Wali Kelas/Admin (Insert/GetAll/GetByUsername/Update/Delete)
* Data Siswa (Insert/GetAll/GetByUsername/Update/Delete)
* Notifikasi Verifikasi Email dan Forgot Password Pada Akun Siswa dan Guru
* Data kelas (Insert/GetAll/GetById/Update/Delete)
* Data Sampah (Softdelete)
* Otomatis Semester dan Tahun Ajaran seiring berjalannya semester dan Tahun Pelajaran yang akan datang
* Absensi Siswa, ketika tidak ada proses input absen maka otomatis dianggap ALPA pada sistem
* Rekap Absensi per kelas dan semester (`GET /api/absensi/rekap`)
* Surat sakit/izin: status Sakit wajib melampirkan surat (PDF, JPG, atau PNG, maksimal 5 MB), Izin boleh dengan atau tanpa surat. Wali kelas/admin mencatatnya lewat `POST /api/absensi/manual` (multipart, kolom `lampiran`); siswa mengajukan sendiri lewat `POST /api/saya/absensi/izin`. Berkas disimpan di folder privat (`PRIVATE_STORAGE`, bawaan `storage_private`) dan hanya bisa dibuka lewat `GET /api/absensi/lampiran/:id` oleh admin, wali kelas kelasnya, atau siswa pemilik
* Status siswa: `GET /api/status-siswa` dan `PATCH /api/siswa/:nis/status` (admin). Status Tidak Aktif, Lulus, Dikeluarkan, atau Pindah menonaktifkan keanggotaan kelas siswa. Siswa baru dari PPDB berstatus Aktif
* Pembayaran: admin membuat tagihan per siswa atau per kelas (`POST /api/pembayaran/`, `/api/pembayaran/kelas`), mencatat pembayaran yang boleh dicicil (`POST /api/pembayaran/:id/bayar`), membatalkan pembayaran, dan mencetak kuitansi (`GET /api/pembayaran/cicilan/:id/kuitansi`). Status lunas/cicil/belum lunas dihitung otomatis dari total pembayaran. Tagihan lama berstatus lunas dibuatkan pembayaran penuh oleh migration; tagihan lama berstatus cicil perlu dicatat ulang cicilannya
* Pembayaran online (Midtrans Snap): siswa membayar sisa tagihan dari portal (`POST /api/saya/pembayaran/:id/online`). Isi `MIDTRANS_SERVER_KEY` dan `MIDTRANS_IS_PRODUCTION` di `.env`, lalu atur **Payment Notification URL** di dashboard Midtrans (Settings > Configuration) ke `{APP_URL}/api/midtrans/notification`. Notifikasi diverifikasi tanda tangannya dan statusnya diambil ulang dari API Midtrans sebelum pembayaran dicatat sebagai cicilan bermetode `midtrans`. Refund tidak membatalkan cicilan secara otomatis; tangani manual lewat menu Pembayaran
* Absensi terlambat: absen masuk setelah jam masuk sekolah (default 07:00, diatur lewat `PUT /api/absensi/pengaturan`) berstatus Terlambat (kode T). Terlambat tetap dihitung hadir di rekap dan raport
* Login siswa: `POST /api/auth/login-siswa` (halaman `/login-siswa`), terpisah dari login admin, guru, dan wali kelas
* Portal siswa (`/api/saya/*`, khusus siswa): ringkasan, jadwal pelajaran, absensi (tanpa Minggu/libur), nilai/raport, dan tagihan milik siswa yang sedang login. Catatan perkembangan guru tidak ditampilkan ke siswa
* Absensi masuk dan pulang: `POST /api/absensi` dengan `jenis` = `masuk` (default) atau `pulang`. Absen pulang hanya untuk siswa yang sudah absen masuk hari itu
* Hari Minggu dan hari libur tidak ada absensi (HADIR maupun ALPA): pemindaian ditolak, ALPA otomatis tidak dibuat, dan rekap tidak menghitung tanggal tersebut. Hari libur dikelola lewat `GET/POST/DELETE /api/hari-libur` (migration sudah berisi libur nasional 2026 dan 2027; cuti bersama ditambah manual)
* Absensi harian dan input manual: `GET /api/absensi/harian?kelas_id=&tanggal=` menampilkan status tiap siswa; `POST /api/absensi/manual` (admin dan wali kelas kelas tersebut) mencatat Sakit (`S`), Izin (`I`), atau Alpa (`A`) pada tanggal yang sudah lewat. HADIR hanya lewat pemindaian QR
* Audit login: setiap percobaan login (admin/guru, siswa, PPDB, Google) dicatat dan bisa dilihat admin lewat `GET /api/audit-login` (filter tipe, status, username, tanggal). Jalankan migration terbaru agar tabel `audit_login` terbentuk
* PPDB (alur seleksi): `status_verifikasi` hanya untuk verifikasi berkas, data diri, dan data orang tua (`PATCH /api/siswa-ppdb/pendaftaran/:username`). Setelah `Diverifikasi`, `status_kelulusan` menjadi `Proses` (menunggu tes tatap muka). Hasil tes ditetapkan admin lewat `PATCH /api/siswa-ppdb/kelulusan/:username`: `Lulus` memindahkan data calon siswa ke data siswa (akun siswa, NIS format tahun+4 digit, relasi orang tua) dan mengirim email pemberitahuan; `Tidak_lulus` menghentikan alur di tahap Tes Seleksi / Wawancara. Jalankan migration terbaru (kolom `pendaftaran.nis_siswa`)
* PPDB (jadwal): admin mengatur tahun ajaran, periode pendaftaran, tanggal/jam/lokasi tes, pengumuman, dan batas lapor diri lewat `PUT /api/siswa-ppdb/pengaturan`; data publiknya di `GET /api/ppdb/pengaturan`. Di luar periode pendaftaran, pembuatan akun dan pengisian formulir ditolak
* PPDB (arsip): saat calon siswa ditetapkan `Lulus`, data PPDB-nya (akun, formulir, dokumen, pendaftaran) di-soft-delete dan tidak muncul lagi di daftar PPDB; data orang tua tetap karena sudah dihubungkan ke siswa. Calon siswa yang sudah lulus melihat pesan berisi NIS saat mencoba login PPDB
* PPDB (lupa sandi): `POST /api/auth/ppdb/forgot-password` mengirim tautan reset ke email calon siswa
* PPDB (keamanan): calon siswa hanya bisa membaca dan mengisi data miliknya sendiri, dan hash password tidak lagi ikut terkirim di respons API


### Perintah untuk menjalankan program golang
```
go run main.go
```

### Build ke production
Windows
```
go build -o app.exe
```
Mac OS/Linux
```
go build -o app
```
##### Note:
Jika ingin mengubah nama pada saat build, ubah pada nama "app"



## Clean cache ketika package error

Gunakan perintah dibawah ini untuk membersihkan package
```
go clean -modcache
```
Dan memperbaharui kembali dengan perintah ini
```
go mod tidy
```

## Cara menjalankan migration 

### Membuat file migration

```
migrate create -ext sql -dir databases/migrations (nama_file)
```
### SQLITE

Up
```
migrate -path databases/migrations -database "sqlite3://database.sqlite" up
```

Down
```
migrate -path databases/migrations -database "sqlite3://database.sqlite" down
```

### Postgree(Recomended)

Up
```
migrate -path databases/migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" up
```

Down
```
migrate -path databases/migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" down
```
### MySQL(Recomended)

Up
```
migrate -path databases/migrations -database "mysql://user:pass@tcp(localhost:3306)/dbname" up
```

Down
```
migrate -path databases/migrations -database "mysql://user:pass@tcp(localhost:3306)/dbname" down
```

## Cara menjalankan seeder
Untuk menjalankan perintah seeder pada golang
```
go run main.go seed
```
##### Note:
Gunakan perintah di atas untuk satu kali menjalankan seeder, setelah itu jalankan "go run main.go" seperti biasa.


##### Note:
Jika terjadi error
```
"gcc" not found
```
Jalankan perintah ini di terminal/cmd/powershell
```
set CGO_ENABLED=0
``

## Endpoint Rekap Absensi

`GET /api/absensi/rekap` (login diperlukan, role 1/2/3)

| Parameter | Wajib | Keterangan |
| --- | --- | --- |
| `kelas_id` | ya | id pada tabel `kelas` |
| `semester_id` | tidak | default: semester yang sedang aktif |
| `mulai`, `selesai` | tidak | rentang tanggal `YYYY-MM-DD` (inklusif) |

Contoh respons:

```json
{
  "success": true,
  "data": [
    { "nis": 1001, "nama": "Budi", "hadir": 20, "sakit": 1, "izin": 0, "alpa": 2, "total": 23 }
  ],
  "total": 1,
  "semester_id": 3,
  "nama_semester": "Ganjil",
  "status": 200
}
```

`GET /api/semester/` sekarang mengembalikan **semua** semester (sebelumnya hanya satu baris) beserta `is_active`.


## Catatan Keamanan (perubahan terbaru)

* **Login Google** kini `POST /api/auth/google/admin` dan `POST /api/auth/google/siswa` dengan body `{"credential": "<ID token Google>"}`.
  Client ID Google hanya dikonfigurasi di frontend (tidak ada `GOOGLE_CLIENT_ID` di backend). Server memverifikasi token ke Google dan memeriksa `iss`, `email_verified`, masa berlaku (dengan toleransi 5 menit untuk selisih jam server), dan umur token maksimal 1 jam (juga dengan toleransi 5 menit). Audience (`aud`) tidak diperiksa. Setiap kegagalan verifikasi dicatat ke log server (bukan ke pesan yang dilihat pengguna) agar mudah didiagnosis bila login Google gagal padahal akun sudah benar; periksa log server untuk alasan sebenarnya (token kedaluwarsa, token terlalu lama, email belum terverifikasi, dll).
  Route lama `GET /api/login-admin/google/:email/:idGoogle/:nameGoogle` dan `GET /api/login/google/...` **dihapus** karena tidak memverifikasi apa pun.
  Aplikasi mobile (Flutter) harus diubah agar mengirim ID token ke endpoint baru.
* `DELETE /api/access-token/:username` kini wajib login dan hanya boleh mencabut token milik sendiri; isi token tidak lagi dikembalikan.
* `GET /api/guru/` kini wajib login (role 1-4). Untuk website publik tersedia `GET /api/public/guru` yang hanya memuat id, nama, status, dan foto.
* `POST /api/absensi` kini wajib login (role 1, 2, 3).
* Jangan commit `.env`. Gunakan `.env.example` sebagai template. Jika `.env copy` sempat ter-commit, jalankan `git rm --cached ".env copy"` dan ganti semua kredensial yang pernah ada di dalamnya.


## Endpoint Penilaian dan Nilai

Semua endpoint wajib login (role 1, 2, 3). Admin mengelola semua penilaian; guru/wali kelas hanya penilaian miliknya,
dan hanya untuk mapel yang diampunya pada tahun ajaran semester tersebut (tabel `guru_mata_pelajaran`).

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/api/jenis-penilaian` | PH, PTS, PAS, dst. |
| GET | `/api/penilaian/mapel-saya` | mapel yang diampu guru yang login pada tahun ajaran semester terpilih (admin: semua mapel), opsional `semester_id` |
| GET | `/api/penilaian/` | filter `kelas_id`, `mata_pelajaran_id`, `semester_id` (opsional semuanya) |
| POST | `/api/penilaian/` | `kelas_id`, `mata_pelajaran_id`, `jenis_penilaian_id`, `nama_penilaian`, `tanggal`, opsional `semester_id` (default aktif), `guru_id` (khusus admin) |
| GET | `/api/penilaian/:id/nilai` | siswa aktif di kelas beserta nilainya |
| PUT | `/api/penilaian/:id/nilai` | `{"nilai":[{"siswa_id":1,"nilai":85.5,"catatan":""}]}`; nilai 0-100 atau `null` untuk mengosongkan |
| DELETE | `/api/penilaian/:id` | menghapus penilaian beserta nilainya |

Predikat dihitung di server: A >= 90, B >= 80, C >= 70, D >= 60, selain itu E.


## Endpoint Raport, Konten Website, dan Pembayaran

| Method | Path | Akses | Keterangan |
| --- | --- | --- | --- |
| GET | `/api/raport/kelas?kelas_id=&semester_id=` | admin, wali kelas kelas tsb | rata-rata dan peringkat satu kelas |
| GET | `/api/raport/siswa/:siswaId?kelas_id=&semester_id=` | admin, wali kelas kelas tsb | nilai per mapel (per jenis penilaian), kehadiran, catatan |
| POST | `/api/catatan` | admin, wali kelas siswa tsb | `siswa_id`, `tanggal`, `catatan`, opsional `kategori`, `semester_id` |
| DELETE | `/api/catatan/:id` | admin, penulis catatan | |
| GET | `/api/public/konten?tipe=berita\|fasilitas\|prestasi` | publik | |
| POST/PUT/DELETE | `/api/konten/` , `/api/konten/:id` | admin | `tipe`, `judul`, `kategori`, `ikon`, `ringkasan`, `isi`, `penulis`, `tanggal`, `unggulan`, `data_tambahan` (JSON) |
| GET/POST/PUT/DELETE | `/api/jenis-pembayaran/` | admin | jenis tidak bisa dihapus bila sudah dipakai |
| GET/POST/PUT/DELETE | `/api/pembayaran/` | admin | filter `siswa_id`, `kelas_id`, `semester_id`, `status` (lunas, cicil, belum_lunas) |

Nilai akhir mapel = rata-rata semua nilai mapel tersebut. Rata-rata raport = rata-rata nilai akhir semua mapel yang sudah bernilai.

**Migrasi baru:** `20261123000000_create_table_konten_website`. Jalankan `migrate ... up` sebelum memakai konten website.

## Perubahan keamanan tambahan

* `JWT_SECRET` kini wajib diisi (minimal 16 karakter); server menolak start bila kosong. Sebelumnya secret dibaca sebelum `.env` dimuat sehingga bisa kosong.
* `AuthMiddleware` dan `AuthMiddlewarePPDB` kini memverifikasi tanda tangan dan masa berlaku JWT (sebelumnya hanya cek database, sehingga token tidak pernah kedaluwarsa). **Semua pengguna perlu login ulang sekali setelah deploy.**
* Token PPDB kini bertipe `UserCalonSiswa` dan tidak bisa dipakai di endpoint staf/siswa, untuk mencegah tabrakan username antara pendaftar PPDB dan pengguna lain.
* `PUT /api/user/change-password/:username` hanya boleh mengubah password milik akun yang sedang login. Sebelumnya pengguna mana pun bisa mengganti password akun lain.
* Link reset password kini kedaluwarsa setelah 24 jam.
* Endpoint `/api/auth/*` dibatasi 30 permintaan per menit per IP. Bila server di belakang reverse proxy, atur `SetTrustedProxies` agar IP pengguna terbaca benar.
