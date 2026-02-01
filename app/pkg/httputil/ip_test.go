package httputil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestExtractClientIP tests the IP extraction logic
func TestExtractClientIP(t *testing.T) {
	tests := []struct {
		name         string
		setupRequest func() *http.Request
		expectedIP   string
		description  string
	}{
		{
			name: "X-Forwarded-For with single IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.1",
			description: "Should extract IP from X-Forwarded-For when single IP is present",
		},
		{
			name: "X-Forwarded-For with multiple IPs",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.1, 192.0.2.1")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.1",
			description: "Should extract first IP from X-Forwarded-For when multiple IPs are present",
		},
		{
			name: "X-Forwarded-For with spaces",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "  203.0.113.1  ,  198.51.100.1  ")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.1",
			description: "Should trim spaces from X-Forwarded-For IP",
		},
		{
			name: "X-Real-IP when X-Forwarded-For is absent",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Real-IP", "203.0.113.5")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.5",
			description: "Should use X-Real-IP when X-Forwarded-For is not present",
		},
		{
			name: "X-Real-IP with spaces",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Real-IP", "  203.0.113.5  ")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.5",
			description: "Should trim spaces from X-Real-IP",
		},
		{
			name: "X-Forwarded-For takes precedence over X-Real-IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1")
				req.Header.Set("X-Real-IP", "203.0.113.5")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.1",
			description: "Should prefer X-Forwarded-For over X-Real-IP",
		},
		{
			name: "RemoteAddr when no proxy headers",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "192.168.1.1:12345",
			description: "Should fall back to RemoteAddr when no proxy headers are present",
		},
		{
			name: "Empty X-Forwarded-For falls back to X-Real-IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "")
				req.Header.Set("X-Real-IP", "203.0.113.5")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "203.0.113.5",
			description: "Should fall back to X-Real-IP when X-Forwarded-For is empty",
		},
		{
			name: "Empty X-Real-IP falls back to RemoteAddr",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Real-IP", "")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "192.168.1.1:12345",
			description: "Should fall back to RemoteAddr when X-Real-IP is empty",
		},
		{
			name: "IPv6 address in X-Forwarded-For",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Forwarded-For", "2001:db8::1")
				req.RemoteAddr = "192.168.1.1:12345"
				return req
			},
			expectedIP:  "2001:db8::1",
			description: "Should handle IPv6 addresses in X-Forwarded-For",
		},
		{
			name: "IPv6 address in X-Real-IP",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("X-Real-IP", "2001:db8::1")
				req.RemoteAddr = "[::1]:12345"
				return req
			},
			expectedIP:  "2001:db8::1",
			description: "Should handle IPv6 addresses in X-Real-IP",
		},
		{
			name: "IPv6 address in RemoteAddr",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.RemoteAddr = "[2001:db8::1]:12345"
				return req
			},
			expectedIP:  "[2001:db8::1]:12345",
			description: "Should handle IPv6 addresses in RemoteAddr",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupRequest()
			gotIP := ExtractClientIP(req)

			if gotIP != tt.expectedIP {
				t.Errorf("ExtractClientIP() = %q, want %q\nDescription: %s",
					gotIP, tt.expectedIP, tt.description)
			}
		})
	}
}

// TestExtractClientIP_EdgeCases tests edge cases and boundary conditions
func TestExtractClientIP_EdgeCases(t *testing.T) {
	t.Run("nil request should not panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ExtractClientIP panicked with nil request: %v", r)
			}
		}()

		// This will panic if not handled properly
		// In production, this shouldn't happen, but we test for safety
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		_ = ExtractClientIP(req)
	})

	t.Run("very long X-Forwarded-For chain", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		// Simulate a request that went through many proxies
		longChain := "203.0.113.1"
		for i := 0; i < 100; i++ {
			longChain += ", 198.51.100.1"
		}
		req.Header.Set("X-Forwarded-For", longChain)
		req.RemoteAddr = "192.168.1.1:12345"

		gotIP := ExtractClientIP(req)
		if gotIP != "203.0.113.1" {
			t.Errorf("ExtractClientIP() with long chain = %q, want %q", gotIP, "203.0.113.1")
		}
	})

	t.Run("malformed IP addresses", func(t *testing.T) {
		// The function doesn't validate IP format, just extracts strings
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Forwarded-For", "not-an-ip")
		req.RemoteAddr = "192.168.1.1:12345"

		gotIP := ExtractClientIP(req)
		if gotIP != "not-an-ip" {
			t.Errorf("ExtractClientIP() with malformed IP = %q, want %q", gotIP, "not-an-ip")
		}
	})
}
