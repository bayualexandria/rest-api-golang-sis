ALTER TABLE `dokumen_persyaratan_calon_siswa` DROP INDEX `idx_dokumen_persyaratan_deleted_at`, DROP COLUMN `deleted_at`;
ALTER TABLE `pendaftaran` DROP INDEX `idx_pendaftaran_deleted_at`, DROP COLUMN `deleted_at`;
ALTER TABLE `calon_siswa` DROP INDEX `idx_calon_siswa_deleted_at`, DROP COLUMN `deleted_at`;
ALTER TABLE `user_calon_siswa` DROP INDEX `idx_user_calon_siswa_deleted_at`, DROP COLUMN `deleted_at`;
