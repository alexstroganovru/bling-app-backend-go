package autheventrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Create inserts a new authentication event into the database
func (r *Repository) Create(ctx context.Context, event *entity.AuthenticationEvent) error {
	query := `
		INSERT INTO auth_events (id, user_id, event_type, ip_address, user_agent, outcome, error_message, created_at)
		VALUES (:id, :user_id, :event_type, :ip_address, :user_agent, :outcome, :error_message, :created_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, event)
	return err
}
