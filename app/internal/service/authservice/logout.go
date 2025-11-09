package authservice

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// LogoutResponse contains the result of a successful logout
type LogoutResponse struct {
	Message string
}

// Logout This method logs the logout event for audit purposes
// Note: JWT tokens are stateless, so logout doesn't invalidate the token server-side
func (s *Service) Logout(ctx context.Context, userID uuid.UUID, ipAddress string, userAgent string, logger *zap.Logger) (*LogoutResponse, error) {
	err := s.LogAuthEvent(
		ctx,
		&userID,
		entity.EventTypeLogout,
		ipAddress,
		userAgent,
		entity.OutcomeSuccess,
		"",
	)

	if err != nil {
		logger.Warn("Failed to log logout event",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
	}

	return &LogoutResponse{
		Message: "Logged out successfully",
	}, nil
}
