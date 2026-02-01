package httputil

import (
	"net/http"
)

type CookieConfig struct {
	Domain   string
	Secure   bool
	SameSite string
}

// SetCookie sets the JWT token as an httpOnly cookie for cross-domain authentication
func SetCookie(w http.ResponseWriter, token string, maxAge int, config CookieConfig) {
	sameSite := http.SameSiteLaxMode
	switch config.SameSite {
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Domain:   config.Domain,
		Path:     "/",
		HttpOnly: true,
		Secure:   config.Secure,
		SameSite: sameSite,
		MaxAge:   maxAge,
	}

	http.SetCookie(w, cookie)
}

// ClearCookie deletes the authentication cookie (for logout)
func ClearCookie(w http.ResponseWriter, config CookieConfig) {
	sameSite := http.SameSiteLaxMode
	switch config.SameSite {
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Domain:   config.Domain,
		Path:     "/",
		HttpOnly: true,
		Secure:   config.Secure,
		SameSite: sameSite,
		MaxAge:   -1, // Negative MaxAge deletes the cookie
	}

	http.SetCookie(w, cookie)
}
