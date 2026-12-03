CREATE TABLE `audit_login` (
    `id` BIGINT(20) PRIMARY KEY NOT NULL AUTO_INCREMENT,
    `username` VARCHAR(100) NOT NULL,
    `tipe` VARCHAR(20) NOT NULL,
    `status` VARCHAR(10) NOT NULL,
    `keterangan` VARCHAR(255),
    `ip_address` VARCHAR(64),
    `user_agent` VARCHAR(255),
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX `idx_audit_login_username` ON `audit_login` (`username`);
CREATE INDEX `idx_audit_login_created_at` ON `audit_login` (`created_at`);
