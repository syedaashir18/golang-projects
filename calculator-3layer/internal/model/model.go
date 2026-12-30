package model

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
}

type Calculation struct {
	ID     int64   `json:"id"`
	UserID int64   `json:"user_id"`
	A      float64 `json:"first_num"`
	B      float64 `json:"sec_num"`
	Op     string  `json:"op"`
	Result float64 `json:"result"`
}
