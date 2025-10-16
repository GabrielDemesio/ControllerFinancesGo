package domain

import "time"

type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}
type Card struct {
	Status     string
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	Name       string  `json:"name"`
	Last4      *string `json:"last_4"`
	ClosingDay int     `json:"closing_day"`
	DueDay     int     `json:"due_day"`
}
type Purchase struct {
	ID           int64
	UserID       int64
	CardID       int64
	ProductName  string
	Description  *string
	Installments int
	TotalCents   int64
	CreatedAt    time.Time
}

type Installment struct {
	ID                int64
	PurchaseID        int64
	UserID            int64
	CardID            int64
	InstallmentNumber int
	Month             string
	AmountCents       int64
	Paid              bool
}
type Invoice struct {
	ID         int64
	UserID     int64
	CardID     int64
	Month      string
	Status     string
	TotalCents int64
}
