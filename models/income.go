package models

import (
	"time"
)

type Income struct {
	ID          int       `json:"id" db:"id"`
	Amount      float64   `json:"amount" db:"amount"`
	Description string    `json:"description" db:"description"`
	Category    string    `json:"category" db:"category"`
	Date        time.Time `json:"date" db:"date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type IncomeCategory string

const (
	Sales      IncomeCategory = "sales"
	Service    IncomeCategory = "service"
	Investment IncomeCategory = "investment"
	Other      IncomeCategory = "other"
)
