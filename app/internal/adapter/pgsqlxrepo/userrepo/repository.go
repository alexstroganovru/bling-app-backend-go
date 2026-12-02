package userrepo

import (
	"errors"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

var (
	SQL_GET_LIST = `
        SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until,
		       last_login_at, created_at, updated_at
        FROM users
        WHERE deleted_at IS NULL
        ORDER BY %s %s
        LIMIT $1 OFFSET $2
	`
	SQL_COUNT_LIST = `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`

	SQL_GET_BY_ID = `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, 
		       last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`
	SQL_GET_BY_USERNAME = `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, 
		       last_login_at, created_at, updated_at
		FROM users
		WHERE username = $1 AND deleted_at IS NULL
	`

	SQL_CREATE = `
		INSERT INTO users (id, username, password, status, token_version, failed_login_attempts)
		VALUES (:id, :username, :password, :status, :token_version, :failed_login_attempts)
	`
	SQL_UPDATE = `
		UPDATE users
		SET username = :username,
		    status = :status,
		    token_version = :token_version,
		    failed_login_attempts = :failed_login_attempts,
		    locked_until = :locked_until,
		    last_login_at = :last_login_at
		WHERE id = :id AND deleted_at IS NULL
	`
	SQL_DELETE      = `DELETE FROM users WHERE id = $1`
	SQL_SOFT_DELETE = `UPDATE users SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
