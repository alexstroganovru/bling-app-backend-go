package httputil

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetCookie(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		maxAge   int
		config   CookieConfig
		wantName string
		wantVal  string
		wantAge  int
	}{
		{
			name:   "Standard cookie",
			token:  "abc-123",
			maxAge: 3600,
			config: CookieConfig{
				Domain:   "example.com",
				Secure:   true,
				SameSite: "lax",
			},
			wantName: "session_token",
			wantVal:  "abc-123",
			wantAge:  3600,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			SetCookie(w, tt.token, tt.maxAge, tt.config)

			result := w.Result()
			cookies := result.Cookies()
			assert.NotEmpty(t, cookies)
			c := cookies[0]

			assert.Equal(t, tt.wantName, c.Name)
			assert.Equal(t, tt.wantVal, c.Value)
			assert.Equal(t, tt.wantAge, c.MaxAge)
			assert.Equal(t, tt.config.Domain, c.Domain)
			assert.Equal(t, tt.config.Secure, c.Secure)
			assert.True(t, c.HttpOnly)
		})
	}
}

func TestClearCookie(t *testing.T) {
	config := CookieConfig{
		Domain:   "example.com",
		Secure:   true,
		SameSite: "lax",
	}

	w := httptest.NewRecorder()
	ClearCookie(w, config)

	result := w.Result()
	cookies := result.Cookies()
	assert.NotEmpty(t, cookies)
	c := cookies[0]

	assert.Equal(t, "session_token", c.Name)
	assert.Equal(t, "", c.Value)
	assert.Equal(t, -1, c.MaxAge)
	assert.Equal(t, config.Domain, c.Domain)
}
