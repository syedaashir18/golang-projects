// Repository layer: sirf database ka kaam.
package repository

import (
	"database/sql"

	"calculator-api/internal/model"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Repository struct {
	db *sql.DB
}

func New(url string) (*Repository, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id            SERIAL PRIMARY KEY,
		username      TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role          TEXT NOT NULL DEFAULT 'user'
	);
	CREATE TABLE IF NOT EXISTS history (
		id       SERIAL PRIMARY KEY,
		a DOUBLE PRECISION, b DOUBLE PRECISION,
		op TEXT, result DOUBLE PRECISION
	);
	-- purani history table mein naya column, data delete nahi hota
	ALTER TABLE history ADD COLUMN IF NOT EXISTS user_id INTEGER;`)
	if err != nil {
		return nil, err
	}
	return &Repository{db: db}, nil
}

func (r *Repository) CreateUser(username, hash string) error {
	_, err := r.db.Exec("INSERT INTO users (username, password_hash) VALUES ($1, $2)", username, hash)
	return err
}

func (r *Repository) FindUser(username string) (model.User, error) {
	var u model.User
	err := r.db.QueryRow("SELECT id, username, password_hash, role FROM users WHERE username = $1", username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role)
	return u, err
}

func (r *Repository) SaveCalculation(c *model.Calculation) error {
	// PostgreSQL me nayi ID "RETURNING id" se milti hai
	return r.db.QueryRow("INSERT INTO history (user_id, a, b, op, result) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		c.UserID, c.A, c.B, c.Op, c.Result).Scan(&c.ID)
}

func (r *Repository) History(userID int64) ([]model.Calculation, error) {
	return r.list("SELECT id, COALESCE(user_id, 0), a, b, op, result FROM history WHERE user_id = $1 ORDER BY id DESC", userID)
}

func (r *Repository) AllHistory() ([]model.Calculation, error) {
	return r.list("SELECT id, COALESCE(user_id, 0), a, b, op, result FROM history ORDER BY id DESC")
}

func (r *Repository) list(query string, args ...any) ([]model.Calculation, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.Calculation{}
	for rows.Next() {
		var c model.Calculation
		if err := rows.Scan(&c.ID, &c.UserID, &c.A, &c.B, &c.Op, &c.Result); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Delete batata hai ke row mili thi ya nahi
func (r *Repository) Delete(id int64) (bool, error) {
	res, err := r.db.Exec("DELETE FROM history WHERE id = $1", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
