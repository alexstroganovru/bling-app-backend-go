package autheventrepo

import (
	"blink-backend/internal/adapter/pgsqlxrepo"
)

type Repository struct {
	pgsqlxrepo.Transactor
}

func NewRepository(transactor pgsqlxrepo.Transactor) *Repository {
	return &Repository{
		Transactor: transactor,
	}
}
