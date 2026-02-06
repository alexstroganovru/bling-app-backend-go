package workspacememberrepo

import (
	"errors"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	ErrMemberNotFound      = errors.New("member not found")
	ErrMemberAlreadyExists = errors.New("member already exists")
)

var (
	SQL_GET_LIST_BY_USER_ID = `
		SELECT id, workspace_id, user_id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE user_id = $1 AND status != $2
		ORDER BY created_at DESC
	`
	SQL_GET_LIST_BY_WORKSPACE_ID = `
		SELECT id, workspace_id, user_id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE workspace_id = $1
		ORDER BY created_at DESC
	`

	SQL_GET_BY_ID = `
		SELECT id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE id = $1
	`
	SQL_GET_BY_WORKSPACE_AND_USER_ID = `
		SELECT id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE workspace_id = $1 AND user_id = $2
	`

	SQL_CREATE = `
		INSERT INTO workspace_memberships (id, workspace_id, user_id, role, status)
		VALUES (:id, :workspace_id, :user_id, :role, :status)
	`
	SQL_UPDATE = `
		UPDATE workspace_memberships
		SET role = :role, status = :status
		WHERE id = :id
	`
	SQL_DELETE = `DELETE FROM workspace_memberships WHERE id = $1`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
