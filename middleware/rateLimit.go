package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateEntry struct {
	count int
	reset time.Time
}

// RateLimit membatasi jumlah request per alamat IP dalam satu jendela waktu
// (untuk memperlambat tebak password dan penyalahgunaan endpoint login/registrasi).
// Catatan: bila server berada di belakang reverse proxy, atur gin SetTrustedProxies
// agar c.ClientIP() membaca IP asli pengguna.
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	hits := make(map[string]*rateEntry)

	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()

		mu.Lock()
		entry, ok := hits[key]
		if !ok || now.After(entry.reset) {
			entry = &rateEntry{reset: now.Add(window)}
			hits[key] = entry
		}
		entry.count++
		blocked := entry.count > max
		retryAfter := int(entry.reset.Sub(now).Seconds()) + 1

		// Bersihkan entri kedaluwarsa agar memori tidak membengkak
		if len(hits) > 10000 {
			for k, v := range hits {
				if now.After(v.reset) {
					delete(hits, k)
				}
			}
		}
		mu.Unlock()

		if blocked {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"message": "Terlalu banyak percobaan, coba lagi beberapa saat lagi.",
				"status":  429,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
