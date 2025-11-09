package app

import (
	"fmt"
	client "net/http"

	"github.com/hanagantig/gracy"
	"go.uber.org/zap"

	"blink-backend/internal/handler/http"
	"blink-backend/internal/handler/http/api/v1"
)

func (a *App) StartHTTPServer() error {
	go func() {
		a.startHTTPServer()
	}()

	err := gracy.Wait()
	if err != nil {
		a.logger.Error("failed to gracefully shutdown server", zap.Error(err))
		return err
	}
	a.logger.Info("server gracefully stopped")
	return nil
}

func (a *App) startHTTPServer() {
	// Get user repository for auth middleware
	userRepo := a.c.getUserRepo()

	handler := v1.NewHandler(a.c.getUseCase(a.logger.(*zap.Logger)), a.cfg, a.logger.(*zap.Logger), userRepo)

	router := http.NewRouter()
	router.
		WithCORS(a.cfg.CORS.AllowedOrigins).
		//WithMetrics().
		//WithHealthChecks(app.hc).
		WithWelcome().
		WithSwagger().
		WithHandler(handler, a.logger).
		WithProfiler()

	srv := http.NewServer(a.cfg.HTTP)
	srv.RegisterRoutes(router)

	gracy.AddCallback(func() error { return srv.Stop() })

	a.logger.Info(fmt.Sprintf("starting HTTP server at %s:%s", a.cfg.HTTP.Host, a.cfg.HTTP.Port))
	err := srv.Start()
	if err != nil {
		a.logger.Fatal("Fail to start %s http server:", zap.String("app", a.cfg.App.Name), zap.Error(err))
	}
}

func (a *App) newHttpClient() *client.Client {
	client := client.Client{}
	return &client
}
