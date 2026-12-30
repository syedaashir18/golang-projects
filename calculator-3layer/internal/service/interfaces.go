package service

import (
	"context"

	"calculator-api/internal/model"
)

// Interface 1: service ko database se kya chahiye
type Repository interface {
	CreateUser(username, hash string) error
	FindUser(username string) (model.User, error)
	SaveCalculation(c *model.Calculation) error
	History(userID int64) ([]model.Calculation, error)
	AllHistory() ([]model.Calculation, error)
	Delete(id int64) (bool, error)
	SaveBatch(ctx context.Context, userID int64, batch model.Batch) error
}
