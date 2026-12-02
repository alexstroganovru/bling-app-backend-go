package projectrepo

import (
	"errors"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectAlreadyExists = errors.New("project already exists")
)

var (
	SQL_GET_LIST = `
		SELECT id, workspace_id, name, slug, status, created_at, updated_at
		FROM projects
		WHERE deleted_at IS NULL
		ORDER BY %s %s
		LIMIT $1 OFFSET $2
	`
	SQL_COUNT_LIST = `SELECT COUNT(*) FROM projects WHERE deleted_at IS NULL`

	SQL_GET_LIST_BY_IDS = `
		SELECT id, workspace_id, name, slug, status, created_at, updated_at
		FROM projects
		WHERE id = ANY($1) AND deleted_at IS NULL
	`

	SQL_GET_BY_ID = `
		SELECT id, workspace_id, name, slug, status, created_at, updated_at
		FROM projects
		WHERE id = $1 AND deleted_at IS NULL
	`
	SQL_GET_BY_SLUG = `
		SELECT id, workspace_id, name, slug, status, created_at, updated_at
		FROM projects
		WHERE slug = $1 AND deleted_at IS NULL
	`

	SQL_CREATE = `
		INSERT INTO projects (id, name, slug, status)
		VALUES (:id, :name, :slug, :status)
	`
	SQL_UPDATE = `
		UPDATE projects
		SET name = :name, slug = :slug, status = :status
		WHERE id = :id AND deleted_at IS NULL
	`
	SQL_DELETE      = `DELETE FROM projects WHERE id = $1`
	SQL_SOFT_DELETE = `UPDATE projects SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
