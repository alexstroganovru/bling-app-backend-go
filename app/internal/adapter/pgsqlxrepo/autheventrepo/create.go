package autheventrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for authentication event
type CreateData struct {
	UserID       *entity.UserID
	EventType    entity.AuthEventType
	IPAddress    *string
	UserAgent    *string
	Outcome      entity.AuthEventOutcome
	ErrorMessage *string
}

// Create inserts a new authentication event into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.AuthenticationEvent, error) {
	event := entity.AuthenticationEvent{
		ID:           entity.NewAuthEventID(),
		UserID:       data.UserID,
		EventType:    data.EventType,
		IPAddress:    data.IPAddress,
		UserAgent:    data.UserAgent,
		Outcome:      data.Outcome,
		ErrorMessage: data.ErrorMessage,
	}

	query := `
		INSERT INTO auth_events (id, user_id, event_type, ip_address, user_agent, outcome, error_message, created_at)
		VALUES (:id, :user_id, :event_type, :ip_address, :user_agent, :outcome, :error_message, NOW())
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, event)
	if err != nil {
		return nil, err
	}

	return &event, nil
}
