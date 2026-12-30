// Database connection sirf yahan banta hai
package database

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const schema = `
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
	ALTER TABLE history ADD COLUMN IF NOT EXISTS user_id INTEGER;
	CREATE TABLE IF NOT EXISTS batch_results (
		batch_id TEXT NOT NULL,
		user_id  INTEGER NOT NULL,
		row_num  INTEGER NOT NULL,
		first_num TEXT, second_num TEXT, op TEXT,
		result DOUBLE PRECISION,
		error  TEXT,
		PRIMARY KEY (batch_id, row_num)
	);`

func Connect(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	// Ping asal connection check karta hai
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
