package service

import (
	"errors"
	"math"

	"calculator-api/internal/model"
)

var (
	ErrDivideByZero = errors.New("zero se divide nahi kar sakte")
	ErrOperator     = errors.New("operator +, -, * ya / hona chahiye")
	ErrTooBig       = errors.New("result bohat bara hai")
	ErrNotFound     = errors.New("ye id nahi mili")
)

type CalculatorService struct {
	repo Repository
}

func NewCalculator(repo Repository) *CalculatorService {
	return &CalculatorService{repo: repo}
}

func (s *CalculatorService) Calculate(userID int64, a, b float64, op string) (model.Calculation, error) {
	c := model.Calculation{UserID: userID, A: a, B: b, Op: op}
	result, err := compute(a, b, op)
	if err != nil {
		return c, err
	}
	c.Result = result
	err = s.repo.SaveCalculation(&c)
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

// compute: asal hisaab, single aur batch dono use karte hain
func compute(a, b float64, op string) (float64, error) {
	var result float64
	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			return 0, ErrDivideByZero
		}
		result = a / b
	default:
		return 0, ErrOperator
	}
	if math.IsInf(result, 0) {
		return 0, ErrTooBig
	}
	return result, nil
}
