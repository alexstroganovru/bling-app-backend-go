package v1

import (
	"github.com/gorilla/mux"

	"blink-backend/internal/handler/http/api/v1/auth"
)

func (h *Handler) GetVersion() string {
	return "v1"
}

func (h *Handler) GetContentType() string {
	return "application/json; charset=UTF-8"
}

func (h *Handler) AddRoutes(r *mux.Router) {
	auth.RegisterRoutes(r, h.auth.handler, h.auth.middleware)
}
