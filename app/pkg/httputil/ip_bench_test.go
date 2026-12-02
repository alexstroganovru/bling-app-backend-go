package httputil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// BenchmarkExtractClientIP benchmarks the IP extraction performance
func BenchmarkExtractClientIP(b *testing.B) {
	benchmarks := []struct {
		name         string
		setupRequest func() *http.Request
	}{
		{
			name: "X-Forwarded-For single IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
		},
		{
			name: "X-Forwarded-For multiple IPs",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.1, 192.0.2.1")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
		},
		{
			name: "X-Real-IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Real-IP", "203.0.113.5")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
		},
		{
			name: "RemoteAddr only",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
		},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			req := bm.setupRequest()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = ExtractClientIP(req)
			}
		})
	}
}
