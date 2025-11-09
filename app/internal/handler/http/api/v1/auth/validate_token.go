package auth

import (
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ValidateToken Validates that a JWT token is still valid (used to check session status)
func (h *Handler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDContextKey).(uuid.UUID)
	if !ok {
		h.logger.Error("Failed to get user_id from context")
		h.respondError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	response, statusCode, err := h.useCase.ValidateToken(r.Context(), userID)
	if err != nil {
		h.logger.Error("Unexpected error during validation", zap.Error(err))
		h.respondError(w, statusCode, "Internal server error", nil)
		return
	}

	h.respondJSON(w, statusCode, response)
}
