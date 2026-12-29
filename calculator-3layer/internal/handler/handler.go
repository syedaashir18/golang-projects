// Handler layer: sirf HTTP request aur response.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"calculator-api/internal/model"
	"calculator-api/internal/service"
)

type Handler struct {
	auth *service.AuthService
	calc *service.CalculatorService
}

func New(auth *service.AuthService, calc *service.CalculatorService) *Handler {
	return &Handler{auth: auth, calc: calc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", h.register)
	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("POST /calculate", h.Authenticate(h.calculate))
	mux.HandleFunc("GET /history", h.Authenticate(h.history))
	// pehle authentication, phir authorization
	mux.HandleFunc("GET /admin/history", h.Authenticate(RequireRole(model.RoleAdmin, h.allHistory)))
	mux.HandleFunc("DELETE /history/{id}", h.Authenticate(RequireRole(model.RoleAdmin, h.remove)))
	return mux
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	err := h.auth.Register(c.Username, c.Password)
	switch {
	case errors.Is(err, service.ErrShortInput):
		sendError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrUserExists):
		sendError(w, http.StatusConflict, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		sendJSON(w, http.StatusCreated, map[string]string{"message": "user ban gaya"})
	}
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	token, err := h.auth.Login(c.Username, c.Password)
	switch {
	case errors.Is(err, service.ErrInvalidLogin):
		sendError(w, http.StatusUnauthorized, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		sendJSON(w, http.StatusOK, map[string]string{"token": token})
	}
}

func (h *Handler) calculate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		A        *float64 `json:"a"`
		B        *float64 `json:"b"`
		Op       string   `json:"op"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.A == nil || req.B == nil {
		sendError(w, http.StatusBadRequest, "sahi JSON me a, b aur op bhejein")
		return
	}
	result, err := h.calc.Calculate(currentUser(r).UserID, *req.A, *req.B, req.Op)
	switch {
	case errors.Is(err, service.ErrDivideByZero), errors.Is(err, service.ErrOperator), errors.Is(err, service.ErrTooBig):
		sendError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		sendJSON(w, http.StatusCreated, result)
	}
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	list, err := h.calc.History(currentUser(r).UserID)
	if err != nil {
		serverError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, list)
}

func (h *Handler) allHistory(w http.ResponseWriter, r *http.Request) {
	list, err := h.calc.AllHistory()
	if err != nil {
		serverError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, list)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "id number honi chahiye")
		return
	}
	err = h.calc.Delete(id)
	switch {
	case errors.Is(err, service.ErrNotFound):
		sendError(w, http.StatusNotFound, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		sendJSON(w, http.StatusOK, map[string]string{"message": "delete ho gaya"})
	}
}

func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	sendError(w, http.StatusInternalServerError, "server error")
}
