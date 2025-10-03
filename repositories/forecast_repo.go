package repositories

import (
	"context"
	"kobi-forecast/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type ForecastRepository interface {
	CreateForecast(ctx context.Context, forecast models.Forecast) error
	GetForecasts(ctx context.Context) ([]models.Forecast, error)
	GetForecastsByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Forecast, error)
	DeleteOldForecasts(ctx context.Context) error
}

type forecastRepo struct {
	conn *pgx.Conn
}

func NewForecastRepository(conn *pgx.Conn) ForecastRepository {
	return &forecastRepo{
		conn: conn,
	}
}

func (fr *forecastRepo) CreateForecast(ctx context.Context, forecast models.Forecast) error {
	query := `INSERT INTO forecasts (month, year, predicted_income, predicted_expense, net_profit, confidence, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := fr.conn.Exec(ctx, query, forecast.Month, forecast.Year, forecast.PredictedIncome, forecast.PredictedExpense, forecast.NetProfit, forecast.Confidence, time.Now(), time.Now())
	return err
}

func (fr *forecastRepo) GetForecasts(ctx context.Context) ([]models.Forecast, error) {
	query := `SELECT id, month, year, predicted_income, predicted_expense, net_profit, confidence, created_at, updated_at FROM forecasts ORDER BY year, month`
	rows, err := fr.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var forecasts []models.Forecast
	for rows.Next() {
		var forecast models.Forecast
		err := rows.Scan(&forecast.ID, &forecast.Month, &forecast.Year, &forecast.PredictedIncome, &forecast.PredictedExpense, &forecast.NetProfit, &forecast.Confidence, &forecast.CreatedAt, &forecast.UpdatedAt)
		if err != nil {
			return nil, err
		}
		forecasts = append(forecasts, forecast)
	}

	return forecasts, nil
}

func (fr *forecastRepo) GetForecastsByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Forecast, error) {
	query := `
		SELECT id, month, year, predicted_income, predicted_expense, net_profit, confidence, created_at, updated_at 
		FROM forecasts 
		WHERE (year * 12 + month) BETWEEN ($1::date) AND ($2::date)
		ORDER BY year, month
	`
	rows, err := fr.conn.Query(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var forecasts []models.Forecast
	for rows.Next() {
		var forecast models.Forecast
		err := rows.Scan(&forecast.ID, &forecast.Month, &forecast.Year, &forecast.PredictedIncome, &forecast.PredictedExpense, &forecast.NetProfit, &forecast.Confidence, &forecast.CreatedAt, &forecast.UpdatedAt)
		if err != nil {
			return nil, err
		}
		forecasts = append(forecasts, forecast)
	}

	return forecasts, nil
}

func (fr *forecastRepo) DeleteOldForecasts(ctx context.Context) error {
	query := `DELETE FROM forecasts WHERE created_at < NOW() - INTERVAL '30 days'`
	_, err := fr.conn.Exec(ctx, query)
	return err
}
