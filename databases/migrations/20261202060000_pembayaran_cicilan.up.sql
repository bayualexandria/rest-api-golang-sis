-- Riwayat pembayaran (cicilan) untuk setiap tagihan di pembayaran_siswa.
-- pembayaran_siswa.nominal = total tagihan; status dihitung dari jumlah cicilan.
CREATE TABLE `pembayaran_cicilan` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL AUTO_INCREMENT,
    `pembayaran_id` BIGINT(20) NOT NULL,
    `jumlah` DECIMAL(15,2) NOT NULL,
    `tanggal_bayar` DATE NOT NULL,
    `metode` VARCHAR(20) NOT NULL DEFAULT 'tunai',
    `keterangan` TEXT,
    `nomor_kuitansi` VARCHAR(40) NOT NULL,
    `dibuat_oleh` VARCHAR(100),
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `deleted_at` TIMESTAMP NULL,
    UNIQUE KEY `uq_pembayaran_cicilan_kuitansi` (`nomor_kuitansi`),
    KEY `idx_pembayaran_cicilan_pembayaran` (`pembayaran_id`),
    CONSTRAINT `fk_pembayaran_cicilan` FOREIGN KEY (`pembayaran_id`)
        REFERENCES `pembayaran_siswa` (`id`) ON DELETE CASCADE
);

-- Tagihan lama berstatus lunas dianggap sudah dibayar penuh.
-- Tagihan lama berstatus cicil tidak punya data jumlah terbayar, jadi dibaca
-- sebagai belum ada pembayaran; catat ulang cicilannya lewat menu Pembayaran.
INSERT INTO `pembayaran_cicilan` (`pembayaran_id`, `jumlah`, `tanggal_bayar`, `metode`, `nomor_kuitansi`, `dibuat_oleh`)
SELECT `id`, `nominal`, COALESCE(`tanggal_pembayaran`, DATE(`created_at`)), 'tunai', CONCAT('KW-LAMA-', `id`), 'migrasi'
FROM `pembayaran_siswa` WHERE `status` = 'lunas';
