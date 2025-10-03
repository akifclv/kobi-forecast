package repositories

import (
	"context"
	"kobi-forecast/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type IncomeRepository interface {
	GetIncomes(ctx context.Context) ([]models.Income, error)
	GetIncomesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Income, error)
	CreateIncome(ctx context.Context, income models.Income) error
	UpdateIncome(ctx context.Context, income models.Income) error
	DeleteIncome(ctx context.Context, id int) error
	GetLast6MonthsIncome(ctx context.Context) ([]float64, error)
}

type incomeRepo struct {
	conn *pgx.Conn
}

func NewIncomeRepository(conn *pgx.Conn) IncomeRepository {
	return &incomeRepo{
		conn: conn,
	}
}

func (ir *incomeRepo) GetIncomes(ctx context.Context) ([]models.Income, error) {
	query := `SELECT id, amount, description, category, date, created_at, updated_at FROM incomes ORDER BY date DESC`
	rows, err := ir.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var incomes []models.Income
	for rows.Next() {
		var income models.Income
		err := rows.Scan(&income.ID, &income.Amount, &income.Description, &income.Category, &income.Date, &income.CreatedAt, &income.UpdatedAt)
		if err != nil {
			return nil, err
		}
		incomes = append(incomes, income)
	}

	return incomes, nil
}

func (ir *incomeRepo) GetIncomesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Income, error) {
	query := `SELECT id, amount, description, category, date, created_at, updated_at FROM incomes WHERE date BETWEEN $1 AND $2 ORDER BY date DESC`
	rows, err := ir.conn.Query(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var incomes []models.Income
	for rows.Next() {
		var income models.Income
		err := rows.Scan(&income.ID, &income.Amount, &income.Description, &income.Category, &income.Date, &income.CreatedAt, &income.UpdatedAt)
		if err != nil {
			return nil, err
		}
		incomes = append(incomes, income)
	}

	return incomes, nil
}

func (ir *incomeRepo) CreateIncome(ctx context.Context, income models.Income) error {
	query := `INSERT INTO incomes (amount, description, category, date, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := ir.conn.Exec(ctx, query, income.Amount, income.Description, income.Category, income.Date, time.Now(), time.Now())
	return err
}

func (ir *incomeRepo) UpdateIncome(ctx context.Context, income models.Income) error {
	query := `UPDATE incomes SET amount = $1, description = $2, category = $3, date = $4, updated_at = $5 WHERE id = $6`
	_, err := ir.conn.Exec(ctx, query, income.Amount, income.Description, income.Category, income.Date, time.Now(), income.ID)
	return err
}

func (ir *incomeRepo) DeleteIncome(ctx context.Context, id int) error {
	query := `DELETE FROM incomes WHERE id = $1`
	_, err := ir.conn.Exec(ctx, query, id)
	return err
}

func (ir *incomeRepo) GetLast6MonthsIncome(ctx context.Context) ([]float64, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0) as monthly_income
		FROM incomes 
		WHERE date >= CURRENT_DATE - INTERVAL '6 months'
		GROUP BY DATE_TRUNC('month', date)
		ORDER BY DATE_TRUNC('month', date)
	`
	rows, err := ir.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var incomes []float64
	for rows.Next() {
		var amount float64
		err := rows.Scan(&amount)
		if err != nil {
			return nil, err
		}
		incomes = append(incomes, amount)
	}

	return incomes, nil
}
