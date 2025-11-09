package autheventrepo

import (
	"github.com/jmoiron/sqlx"

	"blink-backend/internal/adapter/pgsqlxrepo"
)

type Repository struct {
	pgsqlxrepo.Transactor
}

func NewRepository(conn *sqlx.DB) *Repository {
	return &Repository{
		pgsqlxrepo.NewTransactor(conn),
	}
}
