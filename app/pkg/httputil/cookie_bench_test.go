package httputil

import (
	"net/http/httptest"
	"testing"
)

func BenchmarkSetCookie(b *testing.B) {
	w := httptest.NewRecorder()
	token := "abc-123-def-456"
	maxAge := 3600
	config := CookieConfig{
		Domain:   "example.com",
		Secure:   true,
		SameSite: "lax",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SetCookie(w, token, maxAge, config)
	}
}

func BenchmarkClearCookie(b *testing.B) {
	w := httptest.NewRecorder()
	config := CookieConfig{
		Domain:   "example.com",
		Secure:   true,
		SameSite: "lax",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ClearCookie(w, config)
	}
}
