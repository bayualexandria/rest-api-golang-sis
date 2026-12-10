-- Surat sakit / izin pada absensi. Berkas disimpan di folder privat (bukan publik);
-- kolom ini hanya menyimpan path relatif di dalam folder tersebut.
ALTER TABLE `absensi_siswa` ADD COLUMN `lampiran` VARCHAR(255) NULL AFTER `keterangan`;
