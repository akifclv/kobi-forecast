package models

import (
	"time"
)

type Forecast struct {
	ID               int       `json:"id" db:"id"`
	Month            int       `json:"month" db:"month"`
	Year             int       `json:"year" db:"year"`
	PredictedIncome  float64   `json:"predicted_income" db:"predicted_income"`
	PredictedExpense float64   `json:"predicted_expense" db:"predicted_expense"`
	NetProfit        float64   `json:"net_profit" db:"net_profit"`
	Confidence       float64   `json:"confidence" db:"confidence"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type ForecastRequest struct {
	MonthlyIncome      float64   `json:"monthly_income"`
	MonthlyExpense     float64   `json:"monthly_expense"`
	Last6MonthsIncome  []float64 `json:"last_6_months_income"`
	Last6MonthsExpense []float64 `json:"last_6_months_expense"`
}

type ForecastResponse struct {
	Forecasts []Forecast      `json:"forecasts"`
	Summary   ForecastSummary `json:"summary"`
}

type ForecastSummary struct {
	TotalPredictedIncome  float64 `json:"total_predicted_income"`
	TotalPredictedExpense float64 `json:"total_predicted_expense"`
	TotalNetProfit        float64 `json:"total_net_profit"`
	AverageMonthlyProfit  float64 `json:"average_monthly_profit"`
}
