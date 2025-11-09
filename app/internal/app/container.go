package app

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"blink-backend/internal/adapter/pgsqlxrepo"

	"blink-backend/internal/usecase"
	"blink-backend/internal/usecase/useauth"

	"blink-backend/internal/service"
	"blink-backend/internal/service/authservice"

	"blink-backend/internal/adapter/pgsqlxrepo/autheventrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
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

func (c *Container) getUseCase(logger *zap.Logger) *usecase.UseCase {
	return usecase.NewUseCase(
		c.getAuthService(),
		logger,
	)
}

func (c *Container) getUseAuth(logger *zap.Logger) *useauth.UseCase {
	return useauth.NewUseCase(c.getAuthService(), logger)
}

// Repositories

func (c *Container) getRepo() *pgsqlxrepo.Repository {
	return pgsqlxrepo.NewRepository()
}

func (c *Container) getUserRepo() *userrepo.Repository {
	return userrepo.NewRepository(c.getPgsqlx())
}

func (c *Container) getAuthEventRepo() *autheventrepo.Repository {
	return autheventrepo.NewRepository(c.getPgsqlx())
}

// Services

func (c *Container) getService() *service.Service {
	return service.NewService()
}

func (c *Container) getAuthService() *authservice.Service {
	return authservice.NewService(c.getUserRepo(), c.getAuthEventRepo())
}
