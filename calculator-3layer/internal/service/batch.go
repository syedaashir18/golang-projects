package service

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"calculator-api/internal/model"
)

const workerCount = 5

var ErrBadCSV = errors.New("CSV file theek nahi")

type job struct {
	rowNum int
	record []string
}

// processRow ek line ka hisaab karta hai. Ghalti ho to Error field bharta hai.
func processRow(j job) model.BatchRow {
	row := model.BatchRow{Row: j.rowNum}
	if len(j.record) != 3 {
		row.Error = "3 columns chahiye"
		return row
	}
	row.FirstNum, row.SecondNum, row.Op = j.record[0], j.record[1], strings.TrimSpace(j.record[2])

	a, errA := parseNumber(row.FirstNum)
	b, errB := parseNumber(row.SecondNum)
	if errA != nil || errB != nil {
		row.Error = "number ghalat hai"
		return row
	}
	result, err := compute(a, b, row.Op)
	if err != nil {
		row.Error = err.Error()
		return row
	}
	row.Result = &result
	return row
}

func parseNumber(s string) (float64, error) {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err == nil && (math.IsNaN(n) || math.IsInf(n, 0)) {
		err = errors.New("number ghalat hai")
	}
	return n, err
}

// readRows file ko line by line parhta hai aur har line "send" ko deta hai
func readRows(r io.Reader, send func(job) error) error {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1 // ghalat columns wali line "failed" banegi

	if _, err := reader.Read(); err != nil { // pehli line header hai
		return fmt.Errorf("%w: %w", ErrBadCSV, err)
	}
	for rowNum := 1; ; rowNum++ {
		record, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: %w", ErrBadCSV, err)
		}
		if err := send(job{rowNum, record}); err != nil {
			return err
		}
	}
}

// Sequential: ek ke baad ek (comparison ke liye)
func processSequential(ctx context.Context, r io.Reader) ([]model.BatchRow, error) {
	var rows []model.BatchRow
	err := readRows(r, func(j job) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		rows = append(rows, processRow(j))
		return nil
	})
	return rows, err
}

// Concurrent: 5 workers
func processConcurrent(ctx context.Context, r io.Reader) ([]model.BatchRow, error) {
	jobs := make(chan job)                            // unbuffered
	results := make(chan model.BatchRow, workerCount) // buffered
	readErr := make(chan error, 1)                    // buffered
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results <- processRow(j)
			}
		}()
	}

	// reader goroutine: jobs bhejta hai
	go func() {
		defer close(jobs)
		readErr <- readRows(r, func(j job) error {
			select {
			case jobs <- j:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()

	// sab workers khatam hon to results band karo
	go func() {
		wg.Wait()
		close(results)
	}()

	// sirf yahi goroutine slice ko chherta hai, is liye race nahi
	var rows []model.BatchRow
	for row := range results {
		rows = append(rows, row)
	}
	if err := <-readErr; err != nil {
		return nil, err
	}

	// original order wapas
	slices.SortFunc(rows, func(x, y model.BatchRow) int { return x.Row - y.Row })
	return rows, nil
}

// ProcessBatch: file process karo, phir database me save karo
func (s *CalculatorService) ProcessBatch(ctx context.Context, userID int64, r io.Reader) (model.Batch, error) {
	rows, err := processConcurrent(ctx, r)
	if err != nil {
		return model.Batch{}, err
	}
	batch := model.Batch{ID: rand.Text(), Total: len(rows), Results: rows}
	for _, row := range rows {
		if row.Error != "" {
			batch.Failed++
		}
	}
	return batch, s.repo.SaveBatch(ctx, userID, batch)
}
