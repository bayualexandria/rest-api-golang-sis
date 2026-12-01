CREATE TABLE `konten_website` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL AUTO_INCREMENT,
    `tipe` VARCHAR(20) NOT NULL,
    `judul` VARCHAR(255) NOT NULL,
    `kategori` VARCHAR(50),
    `ikon` VARCHAR(20),
    `ringkasan` TEXT,
    `isi` TEXT,
    `penulis` VARCHAR(100),
    `tanggal` DATE NULL,
    `unggulan` TINYINT(1) NOT NULL DEFAULT 0,
    `data_tambahan` TEXT,
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `deleted_at` TIMESTAMP NULL
);
