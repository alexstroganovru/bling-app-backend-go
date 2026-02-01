package app

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"blink-backend/internal/adapter/pgsqlxrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/autheventrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacelogrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"

	"blink-backend/internal/service"
	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/userservice"
	"blink-backend/internal/service/workspacelogservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceservice"

	"blink-backend/internal/usecase"
	"blink-backend/internal/usecase/useauth"
	"blink-backend/internal/usecase/useworkspace"
	"blink-backend/internal/usecase/useworkspacemember"
)

type Container struct {
	pgsqlx *sqlx.DB
	http   *http.Client

	transactor *pgsqlxrepo.Transactor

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

// getTransactor returns a shared Transactor instance for cross-repository transactions
func (c *Container) getTransactor() pgsqlxrepo.Transactor {
	if c.transactor == nil {
		transactor := pgsqlxrepo.NewTransactor(c.getPgsqlx())
		c.transactor = &transactor
	}
	return *c.transactor
}

// Repositories

func (c *Container) getRepo() *pgsqlxrepo.Repository {
	return pgsqlxrepo.NewRepository()
}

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

// Services

func (c *Container) getService() *service.Service {
	return service.NewService()
}

func (c *Container) getUserService() *userservice.Service {
	return userservice.NewService(c.getUserRepo(), a.logger.(*zap.Logger))
}

func (c *Container) getAuthEventService() *autheventservice.Service {
	return autheventservice.NewService(c.getAuthEventRepo(), a.logger.(*zap.Logger))
}

func (c *Container) getWorkspaceService() *workspaceservice.Service {
	return workspaceservice.NewService(c.getWorkspaceRepo(), a.logger.(*zap.Logger))
}

func (c *Container) getWorkspaceLogService() *workspacelogservice.Service {
	return workspacelogservice.NewService(c.getWorkspaceLogRepo(), a.logger.(*zap.Logger))
}

func (c *Container) getWorkspaceMemberService() *workspacememberservice.Service {
	return workspacememberservice.NewService(c.getWorkspaceMemberRepo(), a.logger.(*zap.Logger))
}

// UseCases

func (c *Container) getUseCase(logger *zap.Logger) *usecase.UseCase {
	return usecase.NewUseCase(
		c.getUserService(),
		c.getAuthEventService(),

		c.getWorkspaceService(),
		c.getWorkspaceMemberService(),
		c.getWorkspaceLogService(),

		logger,
	)
}

func (c *Container) getUseAuth(logger *zap.Logger) *useauth.UseCase {
	return useauth.NewUseCase(c.getUserService(), c.getAuthEventService(), logger)
}

func (c *Container) getWorkspaceUseCase(logger *zap.Logger) *useworkspace.UseCase {
	return useworkspace.NewUseCase(
		c.getWorkspaceService(),
		c.getWorkspaceMemberService(),
		c.getWorkspaceLogService(),

		logger,
	)
}

func (c *Container) getWorkspaceMemberUseCase(logger *zap.Logger) *useworkspacemember.UseCase {
	return useworkspacemember.NewUseCase(
		c.getWorkspaceService(),
		c.getWorkspaceMemberService(),
		c.getWorkspaceLogService(),

		logger,
	)
}
