package app

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"blink-backend/internal/adapter/pgsqlxrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/autheventrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacelogrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspaceprojectrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"

	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/projectservice"
	"blink-backend/internal/service/userservice"
	"blink-backend/internal/service/workspacelogservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceprojectservice"
	"blink-backend/internal/service/workspaceservice"

	"blink-backend/internal/usecase"
)

type Container struct {
	pgsqlx *sqlx.DB
	http   *http.Client
	logger *zap.Logger

	transactor *pgsqlxrepo.Transactor
}

func NewContainer(pgSqlxConn *sqlx.DB, httpClient *http.Client, logger *zap.Logger) *Container {
	return &Container{
		pgsqlx: pgSqlxConn,
		http:   httpClient,
		logger: logger,
	}
}

// Adapters

func (c *Container) getPgsqlx() *sqlx.DB {
	return c.pgsqlx
}

func (c *Container) getHttp() *http.Client {
	return c.http
}

// getTransactor returns a shared Transactor instance for cross-repository transactions
func (c *Container) getTransactor() pgsqlxrepo.Transactor {
	if c.transactor == nil {
		transactor := pgsqlxrepo.NewTransactor(c.getPgsqlx())
		c.transactor = &transactor
	}
	return *c.transactor
}

// Repositories

func (c *Container) getUserRepo() *userrepo.Repository {
	return userrepo.NewRepository(c.getTransactor())
}

func (c *Container) getAuthEventRepo() *autheventrepo.Repository {
	return autheventrepo.NewRepository(c.getTransactor())
}

func (c *Container) getWorkspaceRepo() *workspacerepo.Repository {
	return workspacerepo.NewRepository(c.getTransactor())
}

func (c *Container) getWorkspaceLogRepo() *workspacelogrepo.Repository {
	return workspacelogrepo.NewRepository(c.getTransactor())
}

func (c *Container) getWorkspaceMemberRepo() *workspacememberrepo.Repository {
	return workspacememberrepo.NewRepository(c.getTransactor())
}

func (c *Container) getWorkspaceProjectRepo() *workspaceprojectrepo.Repository {
	return workspaceprojectrepo.NewRepository(c.getTransactor())
}

func (c *Container) getProjectRepo() *projectrepo.Repository {
	return projectrepo.NewRepository(c.getTransactor())
}

// Services

func (c *Container) getUserService() *userservice.Service {
	return userservice.NewService(c.getUserRepo(), c.logger)
}

func (c *Container) getAuthEventService() *autheventservice.Service {
	return autheventservice.NewService(c.getAuthEventRepo(), c.logger)
}

func (c *Container) getWorkspaceService() *workspaceservice.Service {
	return workspaceservice.NewService(c.getWorkspaceRepo(), c.logger)
}

func (c *Container) getWorkspaceLogService() *workspacelogservice.Service {
	return workspacelogservice.NewService(c.getWorkspaceLogRepo(), c.logger)
}

func (c *Container) getWorkspaceMemberService() *workspacememberservice.Service {
	return workspacememberservice.NewService(c.getWorkspaceMemberRepo(), c.logger)
}

func (c *Container) getWorkspaceProjectService() *workspaceprojectservice.Service {
	return workspaceprojectservice.NewService(
		c.getWorkspaceProjectRepo(),
		c.getProjectService(),
		c.logger,
	)
}

func (c *Container) getProjectService() *projectservice.Service {
	return projectservice.NewService(c.getProjectRepo(), c.logger)
}

// UseCases

func (c *Container) getUseCase() *usecase.UseCase {
	return usecase.NewUseCase(
		c.getUserService(),
		c.getAuthEventService(),

		c.getWorkspaceService(),
		c.getWorkspaceMemberService(),
		c.getWorkspaceLogService(),
		c.getWorkspaceProjectService(),

		c.getProjectService(),

		c.logger,
	)
}
