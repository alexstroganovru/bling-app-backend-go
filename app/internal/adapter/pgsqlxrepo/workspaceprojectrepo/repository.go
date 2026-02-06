package workspaceprojectrepo

import (
	"errors"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	ErrProjectNotFound = errors.New("project not found")
)

var (
	SQL_GET_LIST = `
		SELECT id, workspace_id, name, slug, status, created_at, updated_at
		FROM projects
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY %s %s
		LIMIT $1 OFFSET $2
	`
	SQL_COUNT_LIST = `
		SELECT COUNT(*)
		FROM projects
		WHERE workspace_id = $1 AND deleted_at IS NULL
	`

	SQL_ATTACH = `
		UPDATE projects 
		SET workspace_id = :workspace_id 
		WHERE id = :project_id AND workspace_id IS NULL AND deleted_at IS NULL
	`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
