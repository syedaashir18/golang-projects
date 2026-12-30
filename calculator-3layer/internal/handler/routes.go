package handler

import (
	"net/http"

	"calculator-api/internal/model"
)

// Saare routes ek jagah
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	// public
	mux.HandleFunc("POST /register", h.register)
	mux.HandleFunc("POST /login", h.login)

	// logged-in user
	mux.HandleFunc("POST /calculate", h.Authenticate(h.calculate))
	mux.HandleFunc("GET /history", h.Authenticate(h.history))

	mux.HandleFunc("POST /batch", h.Authenticate(h.batch))

	// sirf admin
	mux.HandleFunc("GET /admin/history", h.Authenticate(RequireRole(model.RoleAdmin, h.allHistory)))
	mux.HandleFunc("DELETE /history/{id}", h.Authenticate(RequireRole(model.RoleAdmin, h.remove)))

	return mux
}
