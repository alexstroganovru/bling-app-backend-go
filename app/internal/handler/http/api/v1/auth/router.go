package auth

import (
	"net/http"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router, authHandler *Handler, authMiddleware *Middleware) {
	r.PathPrefix("/auth").Subrouter()

	r.HandleFunc("/register", authHandler.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", authHandler.Login).Methods(http.MethodPost)

	protected := r
	protected.Use(authMiddleware.ValidateToken)
	protected.HandleFunc("/validate", authHandler.ValidateToken).Methods(http.MethodGet)
	protected.HandleFunc("/logout", authHandler.Logout).Methods(http.MethodPost)
}
