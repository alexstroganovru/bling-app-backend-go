package autheventservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/autheventrepo"
)

// CreateAuthEventInput contains the parameters for create authentication event
type CreateAuthEventInput struct {
	UserID       *entity.UserID
	EventType    entity.AuthEventType
	IPAddress    string
	UserAgent    string
	Outcome      entity.AuthEventOutcome
	ErrorMessage string
}

// CreateAuthEvent is a public method to log authentication events
func (s *Service) CreateAuthEvent(ctx context.Context, input CreateAuthEventInput) (*entity.AuthenticationEvent, error) {
	userID := ""
	if input.UserID != nil {
		userID = input.UserID.String()
	}

	authEvent, err := s.repository.Create(ctx, newCreateData(input))
	if err != nil {
		s.logger.Error("Failed to create authentication event",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, ErrAuthEventFailedToCreate
	}

	authUserID := ""
	if authEvent.UserID != nil {
		authUserID = authEvent.UserID.String()
	}

	s.logger.Info("Authentication event created successfully",
		zap.String("user_id", authUserID),
		zap.String("event_type", string(authEvent.EventType)),
	)

	return authEvent, nil
}

func newCreateData(input CreateAuthEventInput) autheventrepo.CreateData {
	var ipPtr, uaPtr, errPtr *string
	if input.IPAddress != "" {
		ipPtr = &input.IPAddress
	}
	if input.UserAgent != "" {
		uaPtr = &input.UserAgent
	}
	if input.ErrorMessage != "" {
		errPtr = &input.ErrorMessage
	}

	return autheventrepo.CreateData{
		UserID:       input.UserID,
		EventType:    input.EventType,
		IPAddress:    ipPtr,
		UserAgent:    uaPtr,
		Outcome:      input.Outcome,
		ErrorMessage: errPtr,
	}
}
