package v1

import (
	"github.com/gorilla/mux"

	"blink-backend/internal/handler/http/api/v1/auth"
	"blink-backend/internal/handler/http/api/v1/workspace"
)

func (h *Handler) GetVersion() string {
	return "v1"
}

func (h *Handler) GetContentType() string {
	return "application/json; charset=UTF-8"
}

func (h *Handler) AddRoutes(r *mux.Router) {
	// Register authentication routes (public + protected)
	auth.RegisterRoutes(r, h.auth, h.auth.middleware)

	// Register workspace routes (all protected)
	workspace.RegisterRoutes(
		r,
		h.workspace.createHandler,
		h.workspace.listHandler,
		h.workspace.updateHandler,
		h.workspace.membership.listHandler,
		h.workspace.membership.updateHandler,
		h.workspace.membership.removeHandler,
		h.auth.middleware,
	)
}
