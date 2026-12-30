package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

type registerRequest struct {
	Username string `json:"username" validate:"required,alphanum,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type calculateRequest struct {
	A  *float64 `json:"first_num" validate:"required"` // pointer: 0 bhi valid hai
	B  *float64 `json:"second_num" validate:"required"`
	Op string   `json:"op" validate:"required,oneof=+ - * /"`
}

// bind: body parhta hai aur validate karta hai
func bind(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // max 1 MB
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	if err := validate.Struct(dst); err != nil {
		sendError(w, http.StatusBadRequest, message(err))
		return false
	}
	return true
}

func message(err error) string {
	var fields validator.ValidationErrors
	if !errors.As(err, &fields) {
		return "invalid input"
	}
	var list []string
	for _, f := range fields {
		rule := f.Tag()
		if f.Param() != "" {
			rule += "=" + f.Param()
		}
		list = append(list, strings.ToLower(f.Field())+" ghalat hai ("+rule+")")
	}
	return strings.Join(list, ", ")
}
