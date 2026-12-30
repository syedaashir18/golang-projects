// Handler layer: sirf HTTP request aur response.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"calculator-api/internal/service"
)

type Handler struct {
	auth Authenticator
	calc Calculator
}

func New(auth Authenticator, calc Calculator) *Handler {
	return &Handler{auth: auth, calc: calc}
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !bind(w, r, &req) {
		return
	}
	err := h.auth.Register(req.Username, req.Password)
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
	var req loginRequest
	if !bind(w, r, &req) {
		return
	}
	token, err := h.auth.Login(req.Username, req.Password)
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
	var req calculateRequest
	if !bind(w, r, &req) {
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
	// input parameter validation: id positive number ho
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || validate.Var(id, "gt=0") != nil {
		sendError(w, http.StatusBadRequest, "id positive number honi chahiye")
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
