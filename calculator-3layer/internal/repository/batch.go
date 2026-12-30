package repository

import (
	"context"

	"calculator-api/internal/model"
)

// SaveBatch: poora batch ek transaction me (ya sab save, ya kuch nahi)
func (r *Repository) SaveBatch(ctx context.Context, userID int64, batch model.Batch) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Commit ke baad yeh kuch nahi karta

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO batch_results
		(batch_id, user_id, row_num, first_num, second_num, op, result, error)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, row := range batch.Results {
		_, err := stmt.ExecContext(ctx, batch.ID, userID, row.Row,
			row.FirstNum, row.SecondNum, row.Op, row.Result, row.Error)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
