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
	ID       int64   `json:"id"`
	UserID   int64   `json:"user_id"`
	A        float64 `json:"first_num"`
	B        float64 `json:"second_num"`
	Op       string  `json:"op"`
	Result   float64 `json:"result"`
}

// BatchRow: CSV ki ek line ka result
type BatchRow struct {
	Row       int      `json:"row"`
	FirstNum  string   `json:"first_num"`
	SecondNum string   `json:"second_num"`
	Op        string   `json:"op"`
	Result    *float64 `json:"result,omitempty"`
	Error     string   `json:"error,omitempty"`
}

type Batch struct {
	ID      string     `json:"batch_id"`
	Total   int        `json:"total"`
	Failed  int        `json:"failed"`
	Results []BatchRow `json:"results"`
}
