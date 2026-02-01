package autheventrepo

import (
	"context"
	"time"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for authentication event
type CreateData struct {
	UserID       *entity.UserID
	EventType    entity.EventType
	IPAddress    *string
	UserAgent    *string
	Outcome      entity.Outcome
	ErrorMessage *string
}

// Create inserts a new authentication event into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.AuthenticationEvent, error) {
	now := time.Now()
	event := entity.AuthenticationEvent{
		ID:           entity.NewAuthEventID(),
		UserID:       data.UserID,
		EventType:    data.EventType,
		IPAddress:    data.IPAddress,
		UserAgent:    data.UserAgent,
		Outcome:      data.Outcome,
		ErrorMessage: data.ErrorMessage,
		CreatedAt:    now,
	}

	query := `
		INSERT INTO auth_events (id, user_id, event_type, ip_address, user_agent, outcome, error_message, created_at)
		VALUES (:id, :user_id, :event_type, :ip_address, :user_agent, :outcome, :error_message, :created_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, event)
	if err != nil {
		return nil, err
	}

	return &event, nil
}
