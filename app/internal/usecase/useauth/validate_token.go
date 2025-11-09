package useauth

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"blink-backend/internal/handler/http/api/v1/models"
)

// ValidateToken orchestrates the token validation process
func (uc *UseCase) ValidateToken(ctx context.Context, userID uuid.UUID) (*models.ValidationResponse, int, error) {
	serviceResponse, err := uc.authService.ValidateToken(ctx, userID, uc.logger)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	response := &models.ValidationResponse{
		UserId: &serviceResponse.UserID,
		Valid:  serviceResponse.Valid,
	}

	return response, http.StatusOK, nil
}
