package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Calculation: request aur history dono ke liye
type Calculation struct {
	ID     int64    `json:"id"`
	A      *float64 `json:"a"`
	B      *float64 `json:"b"`
	Op     string   `json:"op"` // + - * /
	Result float64  `json:"result"`
}

var db *sql.DB

func main() {
	var err error
	// password code mein nahi, PGPASSWORD se aata hai
	db, err = sql.Open("pgx", "postgres://aashir@localhost:5432/calculator")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS history (
		id SERIAL PRIMARY KEY,
		a DOUBLE PRECISION, b DOUBLE PRECISION,
		op TEXT, result DOUBLE PRECISION)`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("POST /calculate", calculate)
	http.HandleFunc("GET /history", history)
	http.HandleFunc("DELETE /history/{id}", remove)

	log.Println("Server chal raha hai: http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}

func send(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func fail(w http.ResponseWriter, status int, msg string) {
	send(w, status, map[string]string{"error": msg})
}

func calculate(w http.ResponseWriter, r *http.Request) {
	var c Calculation
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.A == nil || c.B == nil {
		fail(w, http.StatusBadRequest, "a, b aur op sahi JSON mein bhejein")
		return
	}

	a, b := *c.A, *c.B
	switch c.Op {
	case "+":
		c.Result = a + b
	case "-":
		c.Result = a - b
	case "*":
		c.Result = a * b
	case "/":
		if b == 0 {
			fail(w, http.StatusBadRequest, "zero se divide nahi ho sakta")
			return
		}
		c.Result = a / b
	default:
		fail(w, http.StatusBadRequest, "op sirf + - * / ho sakta hai")
		return
	}
	if math.IsInf(c.Result, 0) {
		fail(w, http.StatusBadRequest, "result bohat bara hai")
		return
	}

	err := db.QueryRow(
		"INSERT INTO history (a, b, op, result) VALUES ($1, $2, $3, $4) RETURNING id",
		a, b, c.Op, c.Result).Scan(&c.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	send(w, http.StatusCreated, c)
}

func history(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, a, b, op, result FROM history ORDER BY id DESC")
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	list := []Calculation{}
	for rows.Next() {
		var c Calculation
		if err := rows.Scan(&c.ID, &c.A, &c.B, &c.Op, &c.Result); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	send(w, http.StatusOK, list)
}

func remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusBadRequest, "id number honi chahiye")
		return
	}
	res, err := db.Exec("DELETE FROM history WHERE id = $1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, http.StatusNotFound, "ye id nahi mili")
		return
	}
	send(w, http.StatusOK, map[string]string{"message": "delete ho gaya"})
}