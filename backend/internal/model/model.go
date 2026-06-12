package model

import "time"

type Role string

const (
	RoleCS        Role = "cs"
	RoleOperation Role = "operation"
)

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         Role   `json:"role"`
}

type PaymentStatus string

const (
	StatusCompleted  PaymentStatus = "completed"
	StatusProcessing PaymentStatus = "processing"
	StatusFailed     PaymentStatus = "failed"
)

type Payment struct {
	ID           string        `json:"id"`
	MerchantName string        `json:"merchant_name"`
	Date         time.Time     `json:"date"`
	Amount       int64         `json:"amount"`
	Status       PaymentStatus `json:"status"`
}

type PaymentSummary struct {
	Total      int `json:"total"`
	Completed  int `json:"completed"`
	Processing int `json:"processing"`
	Failed     int `json:"failed"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	Role  Role   `json:"role"`
}

type PaymentListResponse struct {
	Payments []Payment      `json:"payments"`
	Summary  PaymentSummary `json:"summary"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
