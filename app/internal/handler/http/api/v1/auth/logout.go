package auth

import (
	"net/http"

	"go.uber.org/zap"

	"blink-backend/pkg/httputil"

	httpctx "blink-backend/internal/handler/http/context"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/usecase/useauth"

	"blink-backend/internal/handler/http/api/v1/models"
)

// Logout Logs the logout event and instructs client to discard the token
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, err := httpctx.GetUserID(r.Context())
	if err != nil {
		h.logger.Warn("User ID not in context", zap.Error(err))
		_ = httputil.RespondError(w, http.StatusUnauthorized, ErrAuthRequired)
		return
	}

	input := NewLogoutInput(userID, httputil.ExtractClientIP(r), r.UserAgent())

	if err := h.useCase.Logout(r.Context(), input); err != nil {
		// 500 Internal Server Error - unexpected error
		h.logger.Error(
			"Unexpected error during logout",
			zap.String("userID", userID.String()),
			zap.Error(err),
		)
		_ = httputil.RespondError(w, http.StatusInternalServerError, service.ErrInternalServer)
		return
	}

	// Clear the authentication cookie across all subdomains
	httputil.ClearCookie(w, httputil.CookieConfig{
		Domain:   h.config.Cookie.Domain,
		Secure:   h.config.Cookie.Secure,
		SameSite: h.config.Cookie.SameSite,
	})

	if err := httputil.RespondJSON(w, http.StatusOK, NewLogoutResponse()); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

func NewLogoutInput(userID entity.UserID, ipAddress string, userAgent string) useauth.LogoutInput {
	return useauth.LogoutInput{
		UserID:    &userID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

func NewLogoutResponse() *models.LogoutResponse {
	return &models.LogoutResponse{Message: "Logout successful"}
}
