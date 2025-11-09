package authservice

import (
	"context"
	"time"

	"github.com/google/uuid"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"
)

type userRepo interface {
	service.Transactor
	Create(ctx context.Context, user *entity.User) error
	FindByUsername(ctx context.Context, username string) (*entity.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
}

type authEventRepo interface {
	service.Transactor
	Create(ctx context.Context, event *entity.AuthenticationEvent) error
}

type Service struct {
	userRepo userRepo

	authEventRepo authEventRepo
}

func NewService(userRepo userRepo, authEventRepo authEventRepo) *Service {
	return &Service{

		userRepo: userRepo,

		authEventRepo: authEventRepo,
	}
}

// LogAuthEvent is a public method to log authentication events
func (s *Service) LogAuthEvent(ctx context.Context, userID *uuid.UUID, eventType entity.EventType, ipAddress, userAgent string, outcome entity.Outcome, errorMessage string) error {
	var ipPtr, uaPtr, errPtr *string
	if ipAddress != "" {
		ipPtr = &ipAddress
	}
	if userAgent != "" {
		uaPtr = &userAgent
	}
	if errorMessage != "" {
		errPtr = &errorMessage
	}

	event := &entity.AuthenticationEvent{
		ID:           uuid.New(),
		UserID:       userID,
		EventType:    eventType,
		IPAddress:    ipPtr,
		UserAgent:    uaPtr,
		Outcome:      outcome,
		ErrorMessage: errPtr,
		CreatedAt:    time.Now(),
	}

	return s.authEventRepo.Create(ctx, event)
}
