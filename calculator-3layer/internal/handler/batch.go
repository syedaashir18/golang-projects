package handler

import (
	"context"
	"errors"
	"net/http"

	"calculator-api/internal/service"
)

func (h *Handler) batch(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // max 10 MB

	file, _, err := r.FormFile("file")
	if err != nil {
		sendError(w, http.StatusBadRequest, "'file' naam se CSV bhejein (max 10 MB)")
		return
	}
	defer r.MultipartForm.RemoveAll() // temporary files delete
	defer file.Close()

	// r.Context() client ke disconnect hone par cancel hota hai
	batch, err := h.calc.ProcessBatch(r.Context(), currentUser(r).UserID, file)
	switch {
	case errors.Is(err, service.ErrBadCSV):
		sendError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, context.Canceled):
		return // client ja chuka hai
	case err != nil:
		serverError(w, err)
	default:
		sendJSON(w, http.StatusCreated, batch)
	}
}
