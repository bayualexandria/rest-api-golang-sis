package controllers

import (
	"backend-api/config"
	"backend-api/models"
	"backend-api/services"
	"bytes"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// =====================================================================
// Pembayaran online dengan Midtrans (Snap)
//
//   POST /api/saya/pembayaran/:id/online                     (siswa) buat transaksi, balas redirect_url
//   POST /api/saya/pembayaran/online/:orderId/sinkron        (siswa) cek status ke Midtrans
//   POST /api/midtrans/notification                          (Midtrans) notifikasi pembayaran
//
// .env:
//   MIDTRANS_SERVER_KEY=...        (Server Key sandbox atau production)
//   MIDTRANS_IS_PRODUCTION=false   (true untuk production)
//
// Status pembayaran tidak dipercaya dari klien maupun dari isi notifikasi saja:
// notifikasi diverifikasi tanda tangannya, lalu status diambil ulang dari API
// Midtrans sebelum pembayaran dicatat.
// =====================================================================

const (
	midtransSnapSandbox = "https://app.sandbox.midtrans.com/snap/v1/transactions"
	midtransSnapProd    = "https://app.midtrans.com/snap/v1/transactions"
	midtransAPISandbox  = "https://api.sandbox.midtrans.com/v2"
	midtransAPIProd     = "https://api.midtrans.com/v2"
)

func midtransServerKey() string { return strings.TrimSpace(os.Getenv("MIDTRANS_SERVER_KEY")) }

func midtransProduksi() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("MIDTRANS_IS_PRODUCTION")), "true")
}

func midtransAktif() bool { return midtransServerKey() != "" }

func midtransURLSnap() string {
	if midtransProduksi() {
		return midtransSnapProd
	}
	return midtransSnapSandbox
}

func midtransURLAPI() string {
	if midtransProduksi() {
		return midtransAPIProd
	}
	return midtransAPISandbox
}

// midtransRequest memanggil API Midtrans dengan Basic Auth (Server Key).
func midtransRequest(method, url string, body interface{}) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, 0, err
	}
	req.SetBasicAuth(midtransServerKey(), "")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return data, resp.StatusCode, err
}

func potongNama(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

// BayarOnlineSaya membuat transaksi Midtrans untuk sisa tagihan milik siswa.
func BayarOnlineSaya(c *gin.Context) {
	siswa, _, ok := siswaSaya(c)
	if !ok {
		return
	}
	if !midtransAktif() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Pembayaran online belum diaktifkan oleh sekolah", "status": 503})
		return
	}

	id, ok := parseIDParam(c, "ID tagihan tidak valid")
	if !ok {
		return
	}

	var tagihan models.PembayaranSiswa
	if err := config.DB.Where("id = ? AND siswa_id = ?", id, siswa.Id).First(&tagihan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tagihan tidak ditemukan", "status": 404})
		return
	}

	dibayar := totalDibayar(config.DB, tagihan.Id)
	sisa := tagihan.Nominal - dibayar
	if sisa <= 0.005 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Tagihan ini sudah lunas", "status": 409})
		return
	}
	gross := int64(math.Ceil(sisa - 0.005))

	// Transaksi yang masih berlaku dan jumlahnya sama dilanjutkan, bukan dibuat ulang.
	now := time.Now()
	var lama models.PembayaranOnline
	err := config.DB.Where("pembayaran_id = ? AND status = ? AND expires_at > ?", tagihan.Id, "pending", now).
		Order("id DESC").First(&lama).Error
	if err == nil {
		if math.Abs(lama.Jumlah-float64(gross)) < 0.5 && lama.RedirectUrl != "" {
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "Melanjutkan pembayaran sebelumnya", "redirect_url": lama.RedirectUrl, "order_id": lama.OrderId, "status": 200})
			return
		}
		// Jumlah berubah (misalnya ada pembayaran lain): batalkan transaksi lama.
		midtransRequest(http.MethodPost, midtransURLAPI()+"/"+lama.OrderId+"/cancel", nil)
		config.DB.Model(&models.PembayaranOnline{}).Where("id = ?", lama.Id).Update("status", "gagal")
	}

	var jenis models.JenisPembayaran
	config.DB.Unscoped().Where("id = ?", tagihan.JenisPembayaranId).First(&jenis)
	namaItem := strings.TrimSpace(jenis.Nama)
	if namaItem == "" {
		namaItem = "Pembayaran sekolah"
	}

	var emailSiswa, namaSiswa string
	if user, ok := currentUser(c); ok {
		emailSiswa = user.Email
		namaSiswa = user.Name
	}
	if namaSiswa == "" {
		namaSiswa = siswa.Nama
	}

	orderID := fmt.Sprintf("SIS-%d-%d", tagihan.Id, now.Unix())
	customer := map[string]interface{}{"first_name": potongNama(namaSiswa, 100)}
	if emailSiswa != "" {
		customer["email"] = emailSiswa
	}
	payload := map[string]interface{}{
		"transaction_details": map[string]interface{}{"order_id": orderID, "gross_amount": gross},
		"item_details": []map[string]interface{}{
			{"id": fmt.Sprintf("JP-%d", tagihan.JenisPembayaranId), "price": gross, "quantity": 1, "name": potongNama(namaItem, 50)},
		},
		"customer_details": customer,
		"callbacks":        map[string]interface{}{"finish": frontendURL() + "/portal?tab=pembayaran"},
		"expiry":           map[string]interface{}{"unit": "hours", "duration": 24},
	}

	data, kode, err := midtransRequest(http.MethodPost, midtransURLSnap(), payload)
	if err != nil || (kode != http.StatusCreated && kode != http.StatusOK) {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": "Gagal membuat transaksi di Midtrans. Coba lagi beberapa saat lagi.", "status": 502})
		return
	}

	var hasil struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(data, &hasil); err != nil || hasil.RedirectURL == "" {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": "Respons Midtrans tidak dapat dibaca", "status": 502})
		return
	}

	kedaluwarsa := now.Add(24 * time.Hour)
	order := models.PembayaranOnline{
		OrderId:      orderID,
		PembayaranId: tagihan.Id,
		SiswaId:      siswa.Id,
		Jumlah:       float64(gross),
		Status:       "pending",
		SnapToken:    hasil.Token,
		RedirectUrl:  hasil.RedirectURL,
		ExpiresAt:    &kedaluwarsa,
	}
	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menyimpan transaksi", "status": 500})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Transaksi dibuat", "redirect_url": hasil.RedirectURL, "order_id": orderID, "status": 201})
}

var errOrderTidakAda = errors.New("order tidak dikenal")

type midtransStatus struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	TransactionID     string `json:"transaction_id"`
}

func signatureMidtrans(orderID, statusCode, gross string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + gross + midtransServerKey()))
	return hex.EncodeToString(sum[:])
}

func signatureValid(m midtransStatus) bool {
	harapan := signatureMidtrans(m.OrderID, m.StatusCode, m.GrossAmount)
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(m.SignatureKey)), []byte(harapan)) == 1
}

// terapkanStatusMidtrans mengambil status order dari API Midtrans (sumber yang
// dipercaya) lalu memperbarui transaksi dan mencatat pembayaran bila sukses.
func terapkanStatusMidtrans(orderID string) (models.PembayaranOnline, error) {
	var order models.PembayaranOnline
	if err := config.DB.Where("order_id = ?", orderID).First(&order).Error; err != nil {
		return order, errOrderTidakAda
	}

	data, kode, err := midtransRequest(http.MethodGet, midtransURLAPI()+"/"+orderID+"/status", nil)
	if err != nil {
		return order, fmt.Errorf("gagal menghubungi Midtrans: %w", err)
	}
	if kode == http.StatusNotFound {
		return order, nil // belum ada transaksi di sisi Midtrans (pelanggan belum memilih metode)
	}
	if kode != http.StatusOK {
		return order, fmt.Errorf("Midtrans membalas status %d", kode)
	}

	var m midtransStatus
	if err := json.Unmarshal(data, &m); err != nil {
		return order, errors.New("respons Midtrans tidak dapat dibaca")
	}
	// Status 404 dikirim Midtrans di dalam body dengan HTTP 200 untuk order yang belum ada.
	if m.OrderID != orderID {
		return order, nil
	}
	if !signatureValid(m) {
		return order, errors.New("tanda tangan respons Midtrans tidak valid")
	}
	gross, err := strconv.ParseFloat(m.GrossAmount, 64)
	if err != nil || math.Abs(gross-order.Jumlah) > 0.5 {
		return order, errors.New("jumlah pembayaran tidak sesuai dengan transaksi")
	}

	sukses := m.TransactionStatus == "settlement" || (m.TransactionStatus == "capture" && m.FraudStatus == "accept")
	statusBaru := "pending"
	switch {
	case sukses:
		statusBaru = "sukses"
	case m.TransactionStatus == "expire":
		statusBaru = "expire"
	case m.TransactionStatus == "deny" || m.TransactionStatus == "cancel" || m.TransactionStatus == "failure":
		statusBaru = "gagal"
	case m.TransactionStatus == "refund" || m.TransactionStatus == "partial_refund" || m.TransactionStatus == "chargeback":
		statusBaru = "refund"
	}

	rincian := map[string]interface{}{
		"transaction_status": m.TransactionStatus,
		"payment_type":       m.PaymentType,
		"transaction_id":     m.TransactionID,
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if statusBaru != "sukses" {
			// Transaksi yang sudah sukses tidak boleh turun lagi kecuali refund.
			if order.Status == "sukses" && statusBaru != "refund" {
				return nil
			}
			rincian["status"] = statusBaru
			return tx.Model(&models.PembayaranOnline{}).Where("id = ?", order.Id).Updates(rincian).Error
		}

		// Balik ke "sukses" hanya satu kali; pemanggilan bersamaan (notifikasi dan
		// sinkron) tidak boleh mencatat pembayaran dua kali.
		rincian["status"] = "sukses"
		hasil := tx.Model(&models.PembayaranOnline{}).
			Where("id = ? AND status <> ?", order.Id, "sukses").
			Updates(rincian)
		if hasil.Error != nil {
			return hasil.Error
		}
		if hasil.RowsAffected == 0 {
			return nil
		}

		var tagihan models.PembayaranSiswa
		if err := tx.Where("id = ?", order.PembayaranId).First(&tagihan).Error; err != nil {
			return err
		}
		ket := "Pembayaran online Midtrans (" + m.PaymentType + ") order " + order.OrderId
		cicilan, err := catatCicilan(tx, tagihan, order.Jumlah, services.TanggalSekolah(time.Now()), "midtrans", ket, "midtrans")
		if err != nil {
			return err
		}
		return tx.Model(&models.PembayaranOnline{}).Where("id = ?", order.Id).Update("cicilan_id", cicilan.Id).Error
	})
	if err != nil {
		return order, err
	}

	config.DB.Where("id = ?", order.Id).First(&order)
	return order, nil
}

// MidtransNotification menerima notifikasi pembayaran dari Midtrans.
// Atur URL ini di dashboard Midtrans: {APP_URL}/api/midtrans/notification
func MidtransNotification(c *gin.Context) {
	if !midtransAktif() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"message": "Midtrans belum dikonfigurasi", "status": 503})
		return
	}

	var m midtransStatus
	if err := c.ShouldBindJSON(&m); err != nil || m.OrderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Notifikasi tidak valid", "status": 400})
		return
	}
	if !signatureValid(m) {
		c.JSON(http.StatusForbidden, gin.H{"message": "Tanda tangan tidak valid", "status": 403})
		return
	}

	if _, err := terapkanStatusMidtrans(m.OrderID); err != nil {
		if errors.Is(err, errOrderTidakAda) {
			// Notifikasi uji dari dashboard Midtrans atau order bukan milik aplikasi ini.
			c.JSON(http.StatusOK, gin.H{"message": "Order tidak dikenal, diabaikan", "status": 200})
			return
		}
		// Balas error agar Midtrans mengirim ulang notifikasi.
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memproses notifikasi", "status": 500})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "OK", "status": 200})
}

// SinkronOnlineSaya memeriksa status satu transaksi ke Midtrans. Dipakai saat siswa
// kembali dari halaman pembayaran, sehingga status langsung terbarui walau
// notifikasi terlambat.
func SinkronOnlineSaya(c *gin.Context) {
	siswa, _, ok := siswaSaya(c)
	if !ok {
		return
	}
	if !midtransAktif() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Pembayaran online belum diaktifkan oleh sekolah", "status": 503})
		return
	}

	orderID := c.Param("orderId")
	var order models.PembayaranOnline
	if err := config.DB.Where("order_id = ? AND siswa_id = ?", orderID, siswa.Id).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Transaksi tidak ditemukan", "status": 404})
		return
	}

	hasil, err := terapkanStatusMidtrans(orderID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": "Gagal memeriksa status pembayaran. Coba lagi sebentar lagi.", "status": 502})
		return
	}

	pesan := map[string]string{
		"sukses":  "Pembayaran berhasil. Terima kasih!",
		"pending": "Pembayaran belum selesai. Selesaikan pembayaran di halaman Midtrans.",
		"gagal":   "Pembayaran gagal atau dibatalkan.",
		"expire":  "Pembayaran kedaluwarsa. Silakan buat pembayaran baru.",
		"refund":  "Pembayaran dikembalikan (refund). Hubungi bendahara sekolah.",
	}[hasil.Status]

	c.JSON(http.StatusOK, gin.H{"success": true, "message": pesan, "data": gin.H{"order_id": hasil.OrderId, "status": hasil.Status}, "status": 200})
}
