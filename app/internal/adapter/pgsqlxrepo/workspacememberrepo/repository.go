package workspacememberrepo

import (
	"errors"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

var (
	ErrMemberNotFound      = errors.New("member not found")
	ErrMemberAlreadyExists = errors.New("member already exists")
)

type Repository struct{ pgsqlxrepo.Transactor }

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{Transactor: transactor}
}
