package handler

import (
	"context"
	"io"

	"calculator-api/internal/model"
	"calculator-api/internal/service"
)

// Interface 2: handler ko login system se kya chahiye
type Authenticator interface {
	Register(username, password string) error
	Login(username, password string) (string, error)
	VerifyToken(token string) (service.Claims, error)
}

// Interface 3: handler ko calculator se kya chahiye
type Calculator interface {
	Calculate(userID int64, a, b float64, op string) (model.Calculation, error)
	History(userID int64) ([]model.Calculation, error)
	AllHistory() ([]model.Calculation, error)
	Delete(id int64) error
	ProcessBatch(ctx context.Context, userID int64, r io.Reader) (model.Batch, error)
}
