-- Transaksi pembayaran online lewat Midtrans (Snap). Satu baris per order_id.
-- Setelah Midtrans mengonfirmasi, pembayaran dicatat ke pembayaran_cicilan.
CREATE TABLE `pembayaran_online` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL AUTO_INCREMENT,
    `order_id` VARCHAR(60) NOT NULL,
    `pembayaran_id` BIGINT(20) NOT NULL,
    `siswa_id` BIGINT(20) NOT NULL,
    `jumlah` DECIMAL(15,2) NOT NULL,
    `status` VARCHAR(20) NOT NULL DEFAULT 'pending',
    `transaction_status` VARCHAR(30),
    `payment_type` VARCHAR(40),
    `transaction_id` VARCHAR(80),
    `snap_token` VARCHAR(100),
    `redirect_url` VARCHAR(500),
    `cicilan_id` BIGINT(20) NULL,
    `expires_at` TIMESTAMP NULL,
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY `uq_pembayaran_online_order` (`order_id`),
    KEY `idx_pembayaran_online_pembayaran` (`pembayaran_id`),
    KEY `idx_pembayaran_online_siswa` (`siswa_id`),
    CONSTRAINT `fk_pembayaran_online_pembayaran` FOREIGN KEY (`pembayaran_id`)
        REFERENCES `pembayaran_siswa` (`id`) ON DELETE CASCADE
);
