package useauth

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"blink-backend/internal/handler/http/api/v1/models"
)

// Logout orchestrates the user logout process
func (uc *UseCase) Logout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) (*models.LogoutResponse, int, error) {
	// Call service layer to handle logout
	serviceResponse, err := uc.authService.Logout(ctx, userID, ipAddress, userAgent, uc.logger)
	if err != nil {
		// This shouldn't fail in practice, but handle it gracefully
		return nil, http.StatusInternalServerError, err
	}

	// Convert service response to handler model
	response := &models.LogoutResponse{
		Message: serviceResponse.Message,
	}

	return response, http.StatusOK, nil
}
