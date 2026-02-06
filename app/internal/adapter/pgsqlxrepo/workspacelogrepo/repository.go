package workspacelogrepo

import (
	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	SQL_CREATE = `
		INSERT INTO workspace_logs (id, workspace_id, editor_id, type, data)
		VALUES (:id, :workspace_id, :editor_id, :type, :data)
	`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
