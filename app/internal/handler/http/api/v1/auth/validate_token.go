package auth

import (
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/internal/handler/http/api/v1/models"
	httpctx "blink-backend/internal/handler/http/context"
	"blink-backend/pkg/httputil"
)

func (h *Handler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	userID, err := httpctx.GetUserID(r.Context())
	if err != nil {
		_ = httputil.RespondError(w, http.StatusUnauthorized, ErrAuthRequired)
		return
	}

	id := uuid.UUID(userID)
	if err := httputil.RespondJSON(w, http.StatusOK, models.ValidationResponse{UserId: &id, Valid: true}); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}
