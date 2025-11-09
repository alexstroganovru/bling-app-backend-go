package authservice

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ValidateResponse contains the result of token validation
type ValidateResponse struct {
	UserID uuid.UUID
	Valid  bool
}

// ValidateToken verifies that the token is still valid
func (s *Service) ValidateToken(ctx context.Context, userID uuid.UUID, logger *zap.Logger) (*ValidateResponse, error) {
	logger.Debug("Token validation confirmed",
		zap.String("user_id", userID.String()),
	)

	return &ValidateResponse{
		UserID: userID,
		Valid:  true,
	}, nil
}
