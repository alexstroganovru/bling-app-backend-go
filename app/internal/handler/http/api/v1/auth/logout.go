package auth

import (
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Logout Logs the logout event and instructs client to discard the token
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDContextKey).(uuid.UUID)
	if !ok {
		h.logger.Error("Failed to get user_id from context")
		h.respondError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	ipAddress := h.extractIPAddress(r)
	userAgent := r.UserAgent()

	response, statusCode, err := h.useCase.Logout(r.Context(), userID, ipAddress, userAgent)
	if err != nil {
		h.logger.Error("Unexpected error during logout", zap.Error(err))
		h.respondError(w, statusCode, "Internal server error", nil)
		return
	}

	h.respondJSON(w, statusCode, response)
}
