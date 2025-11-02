package v1

import (
	"github.com/gorilla/mux"
)

func (h *Handler) GetVersion() string {
	return "v1"
}

func (h *Handler) GetContentType() string {
	return "application/json; charset=UTF-8"
}

func (h *Handler) AddRoutes(r *mux.Router) {}
