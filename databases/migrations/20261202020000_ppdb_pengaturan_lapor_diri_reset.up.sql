CREATE TABLE `ppdb_pengaturan` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL,
    `tahun_ajaran` VARCHAR(20) NOT NULL DEFAULT '',
    `pendaftaran_mulai` VARCHAR(10) NOT NULL DEFAULT '',
    `pendaftaran_selesai` VARCHAR(10) NOT NULL DEFAULT '',
    `tanggal_tes` VARCHAR(10) NOT NULL DEFAULT '',
    `jam_tes` VARCHAR(5) NOT NULL DEFAULT '',
    `lokasi_tes` VARCHAR(255) NOT NULL DEFAULT '',
    `tanggal_pengumuman` VARCHAR(10) NOT NULL DEFAULT '',
    `batas_lapor_diri` VARCHAR(10) NOT NULL DEFAULT '',
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE `ppdb_password_reset_tokens` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL AUTO_INCREMENT,
    `email` VARCHAR(255) NOT NULL,
    `token` VARCHAR(512) NOT NULL,
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX `idx_ppdb_reset_email` ON `ppdb_password_reset_tokens` (`email`);

ALTER TABLE `pendaftaran` ADD COLUMN `lapor_diri_at` TIMESTAMP NULL AFTER `nis_siswa`;
