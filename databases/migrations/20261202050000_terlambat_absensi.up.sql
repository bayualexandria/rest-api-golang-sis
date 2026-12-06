-- Status kehadiran "Terlambat" (kode T) untuk absen masuk setelah jam masuk sekolah.
INSERT INTO `status_kehadiran` (`nama_status`, `kode`)
SELECT 'Terlambat', 'T' FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM `status_kehadiran` WHERE `kode` = 'T');

-- Jam masuk sekolah (batas terlambat). Ubah lewat menu Pengaturan Absensi.
CREATE TABLE `absensi_pengaturan` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL,
    `jam_masuk` VARCHAR(5) NOT NULL DEFAULT '07:00',
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
INSERT IGNORE INTO `absensi_pengaturan` (`id`, `jam_masuk`) VALUES (1, '07:00');
