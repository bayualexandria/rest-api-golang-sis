-- Soft delete untuk data PPDB calon siswa yang sudah lulus dan menjadi siswa.
ALTER TABLE `user_calon_siswa` ADD COLUMN `deleted_at` TIMESTAMP NULL, ADD INDEX `idx_user_calon_siswa_deleted_at` (`deleted_at`);
ALTER TABLE `calon_siswa` ADD COLUMN `deleted_at` TIMESTAMP NULL, ADD INDEX `idx_calon_siswa_deleted_at` (`deleted_at`);
ALTER TABLE `pendaftaran` ADD COLUMN `deleted_at` TIMESTAMP NULL, ADD INDEX `idx_pendaftaran_deleted_at` (`deleted_at`);
ALTER TABLE `dokumen_persyaratan_calon_siswa` ADD COLUMN `deleted_at` TIMESTAMP NULL, ADD INDEX `idx_dokumen_persyaratan_deleted_at` (`deleted_at`);

-- Calon siswa yang sudah lulus dan terpindah (nis_siswa terisi) langsung diarsipkan.
UPDATE `user_calon_siswa` SET `deleted_at` = NOW()
 WHERE `username` IN (SELECT `nomor_pendaftaran` FROM `pendaftaran` WHERE `nis_siswa` IS NOT NULL);
UPDATE `calon_siswa` SET `deleted_at` = NOW()
 WHERE `id_user_calon_siswa` IN (SELECT `nomor_pendaftaran` FROM `pendaftaran` WHERE `nis_siswa` IS NOT NULL);
UPDATE `dokumen_persyaratan_calon_siswa` SET `deleted_at` = NOW()
 WHERE `id_user_calon_siswa` IN (SELECT `nomor_pendaftaran` FROM `pendaftaran` WHERE `nis_siswa` IS NOT NULL);
UPDATE `pendaftaran` SET `deleted_at` = NOW() WHERE `nis_siswa` IS NOT NULL;
