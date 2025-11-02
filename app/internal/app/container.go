package app

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"blink-backend/internal/adapter/pgsqlxrepo"
	"blink-backend/internal/service"
	"blink-backend/internal/usecase"
)

type Container struct {
	pgsqlx *sqlx.DB
	http   *http.Client

	deps map[string]interface{}
}

func NewContainer(pgSqlxConn *sqlx.DB, httpClient *http.Client) *Container {
	return &Container{
		pgsqlx: pgSqlxConn,
		http:   httpClient,

		deps: make(map[string]interface{}),
	}
}

// Adapters

func (c *Container) getPgsqlx() *sqlx.DB {
	return c.pgsqlx
}

func (c *Container) getHttp() *http.Client {
	return c.http
}

// UseCases

func (c *Container) getUseCase() *usecase.UseCase {
	return usecase.NewUseCase()
}

// Repositories

func (c *Container) getRepo() *pgsqlxrepo.Repository {
	return pgsqlxrepo.NewRepository()
}

// Services

func (c *Container) getService() *service.Service {
	return service.NewService()
}
