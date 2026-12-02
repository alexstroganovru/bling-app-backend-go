package workspacerepo

import (
	"blink-backend/internal/adapter/pgsqlxrepo"
	"errors"
)

var (
	ErrWorkspaceNotFound      = errors.New("workspace not found")
	ErrWorkspaceAlreadyExists = errors.New("workspace already exists")
)

var (
	SQL_GET_LIST = `
        SELECT id, name, slug, status, created_at, updated_at
        FROM workspaces
        WHERE deleted_at IS NULL
        ORDER BY %s %s
        LIMIT $1 OFFSET $2
	`
	SQL_COUNT_LIST = `SELECT COUNT(*) FROM workspaces WHERE deleted_at IS NULL`

	SQL_GET_LIST_BY_IDS = `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE id = ANY($1) AND deleted_at IS NULL
	`

	SQL_GET_BY_ID = `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE id = $1 AND deleted_at IS NULL
	`
	SQL_GET_BY_SLUG = `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE slug = $1 AND deleted_at IS NULL
	`

	SQL_CREATE = `
		INSERT INTO workspaces (id, name, slug, status)
		VALUES (:id, :name, :slug, :status)
	`
	SQL_UPDATE = `
		UPDATE workspaces
		SET name = :name, slug = :slug, status = :status
		WHERE id = :id AND deleted_at IS NULL
	`
	SQL_DELETE      = `DELETE FROM workspaces WHERE id = $1`
	SQL_SOFT_DELETE = `UPDATE workspaces SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
