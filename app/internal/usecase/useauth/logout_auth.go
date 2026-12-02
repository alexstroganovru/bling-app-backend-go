package useauth

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/autheventservice"
)

// LogoutInput contains the parameters for user logout
type LogoutInput struct {
	UserID    *entity.UserID
	IPAddress string
	UserAgent string
}

// Logout orchestrates the user logout process
func (uc *UseCase) Logout(ctx context.Context, input LogoutInput) error {
	_, err := uc.authEventService.CreateAuthEvent(ctx, newCreateAuthEventLogoutInput(input))
	if err != nil {
		userID := ""
		if input.UserID != nil {
			userID = input.UserID.String()
		}
		uc.logger.Error("Unexpected error during logout",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func newCreateAuthEventLogoutInput(input LogoutInput) autheventservice.CreateAuthEventInput {
	return autheventservice.CreateAuthEventInput{
		UserID:    input.UserID,
		EventType: entity.AuthEventLogout,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
		Outcome:   entity.AuthEventOutcomeSuccess,
	}
}
