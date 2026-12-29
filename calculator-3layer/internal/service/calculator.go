package service

import (
	"errors"
	"math"

	"calculator-api/internal/model"
	"calculator-api/internal/repository"
)

var (
	ErrDivideByZero = errors.New("zero se divide nahi kar sakte")
	ErrOperator     = errors.New("operator +, -, * ya / hona chahiye")
	ErrTooBig       = errors.New("result bohat bara hai")
	ErrNotFound     = errors.New("ye id nahi mili")
)

type CalculatorService struct {
	repo *repository.Repository
}

func NewCalculator(repo *repository.Repository) *CalculatorService {
	return &CalculatorService{repo: repo}
}

func (s *CalculatorService) Calculate(userID int64, a, b float64, op string) (model.Calculation, error) {
	c := model.Calculation{UserID: userID, A: a, B: b, Op: op}
	switch op {
	case "+":
		c.Result = a + b
	case "-":
		c.Result = a - b
	case "*":
		c.Result = a * b
	case "/":
		if b == 0 {
			return c, ErrDivideByZero
		}
		c.Result = a / b
	default:
		return c, ErrOperator
	}
	if math.IsInf(c.Result, 0) {
		return c, ErrTooBig
	}
	err := s.repo.SaveCalculation(&c)
	return c, err
}

func (s *CalculatorService) History(userID int64) ([]model.Calculation, error) {
	return s.repo.History(userID)
}

func (s *CalculatorService) AllHistory() ([]model.Calculation, error) {
	return s.repo.AllHistory()
}

func (s *CalculatorService) Delete(id int64) error {
	found, err := s.repo.Delete(id)
	if err == nil && !found {
		return ErrNotFound
	}
	return err
}
