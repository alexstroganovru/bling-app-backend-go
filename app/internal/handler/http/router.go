package http

import (
	"encoding/json"
	"net/http"
	"net/http/pprof"

	"github.com/gorilla/mux"

	"blink-backend/pkg/logger"
	"blink-backend/pkg/middleware"
)

type HandlerRouter interface {
	AddRoutes(r *mux.Router)
	GetVersion() string
	GetContentType() string
}

type Router struct {
	router *mux.Router
}

func NewRouter() *Router {
	return &Router{router: mux.NewRouter()}
}

func (r *Router) WithMetrics() *Router {
	//r.router.Use(promlib.NewMiddleware(promlib.DefHTTPRequestDurBuckets).Handler)
	//r.router.Use(tracing.NewHTTPMiddleware(opentracing.GlobalTracer()).Handler)

	return r
}

func (r *Router) WithSwagger() *Router {
	// Serve OpenAPI spec
	r.router.HandleFunc("/swagger/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "./api/v1/openapi.yaml")
	}).Methods("GET")

	// Serve Swagger UI
	r.router.HandleFunc("/swagger", func(w http.ResponseWriter, req *http.Request) {
		html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Bling API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui.css">
    <style>
        body { margin: 0; padding: 0; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "/swagger/openapi.yaml",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	}).Methods("GET")

	return r
}

func (r *Router) WithHandler(h HandlerRouter, logger logger.Logger) *Router {
	api := r.router.PathPrefix("/api/" + h.GetVersion()).Subrouter()

	// Add middleware in order: correlation ID -> context -> access log
	api.Use(middleware.CorrelationIDMiddleware())
	api.Use(middleware.AddContextMiddleware(logger))
	api.Use(middleware.AccessLogMiddleware(logger))

	h.AddRoutes(api)

	return r
}

func (r *Router) WithCORS(allowedOrigins string) *Router {
	r.router.Use(middleware.CORSMiddleware(allowedOrigins))
	return r
}

func (r *Router) WithProfiler() *Router {
	r.router.HandleFunc("/debug/pprof/", pprof.Index)
	// Not securely - so disable it
	// r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	r.router.HandleFunc("/debug/pprof/profile", pprof.Profile)
	r.router.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	r.router.HandleFunc("/debug/pprof/trace", pprof.Trace)

	r.router.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
	r.router.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	r.router.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate"))
	r.router.Handle("/debug/pprof/block", pprof.Handler("block"))
	r.router.Handle("/debug/pprof/allocs", pprof.Handler("allocs"))
	r.router.Handle("/debug/pprof/mutex", pprof.Handler("mutex"))

	return r
}

func (r *Router) WithWelcome() *Router {
	r.router.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":        "running",
			"message":       "Bling Backend API",
			"version":       "v1",
			"documentation": "/swagger/",
			"endpoints": map[string]string{
				"health": "GET /api/v1/ping",
			},
		})
	}).Methods("GET")
	return r
}
