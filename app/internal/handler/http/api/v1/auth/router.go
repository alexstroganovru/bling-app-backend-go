package auth

import (
	"net/http"

	"github.com/gorilla/mux"

	"blink-backend/internal/handler/http/middleware"
)

func RegisterRoutes(r *mux.Router, handler *Handler, authMiddleware *middleware.AuthMiddleware) {
	public := r.PathPrefix("/auth").Subrouter()
	public.HandleFunc("/register", handler.Register).Methods(http.MethodPost)
	public.HandleFunc("/login", handler.Login).Methods(http.MethodPost)

	protected := r.PathPrefix("/auth").Subrouter()
	protected.Use(authMiddleware.ValidateToken)
	protected.HandleFunc("/validate", handler.ValidateToken).Methods(http.MethodGet)
	protected.HandleFunc("/logout", handler.Logout).Methods(http.MethodPost)
}
