package repositories

import (
	"context"
	"kobi-forecast/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type ExpenseRepository interface {
	GetExpenses(ctx context.Context) ([]models.Expense, error)
	GetExpensesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Expense, error)
	CreateExpense(ctx context.Context, expense models.Expense) error
	UpdateExpense(ctx context.Context, expense models.Expense) error
	DeleteExpense(ctx context.Context, id int) error
	GetLast6MonthsExpense(ctx context.Context) ([]float64, error)
}

type expenseRepo struct {
	conn *pgx.Conn
}

func NewExpenseRepository(conn *pgx.Conn) ExpenseRepository {
	return &expenseRepo{
		conn: conn,
	}
}

func (er *expenseRepo) GetExpenses(ctx context.Context) ([]models.Expense, error) {
	query := `SELECT id, amount, description, category, date, created_at, updated_at FROM expenses ORDER BY date DESC`
	rows, err := er.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var expense models.Expense
		err := rows.Scan(&expense.ID, &expense.Amount, &expense.Description, &expense.Category, &expense.Date, &expense.CreatedAt, &expense.UpdatedAt)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}

	return expenses, nil
}

func (er *expenseRepo) GetExpensesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Expense, error) {
	query := `SELECT id, amount, description, category, date, created_at, updated_at FROM expenses WHERE date BETWEEN $1 AND $2 ORDER BY date DESC`
	rows, err := er.conn.Query(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var expense models.Expense
		err := rows.Scan(&expense.ID, &expense.Amount, &expense.Description, &expense.Category, &expense.Date, &expense.CreatedAt, &expense.UpdatedAt)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}

	return expenses, nil
}

func (er *expenseRepo) CreateExpense(ctx context.Context, expense models.Expense) error {
	query := `INSERT INTO expenses (amount, description, category, date, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := er.conn.Exec(ctx, query, expense.Amount, expense.Description, expense.Category, expense.Date, time.Now(), time.Now())
	return err
}

func (er *expenseRepo) UpdateExpense(ctx context.Context, expense models.Expense) error {
	query := `UPDATE expenses SET amount = $1, description = $2, category = $3, date = $4, updated_at = $5 WHERE id = $6`
	_, err := er.conn.Exec(ctx, query, expense.Amount, expense.Description, expense.Category, expense.Date, time.Now(), expense.ID)
	return err
}

func (er *expenseRepo) DeleteExpense(ctx context.Context, id int) error {
	query := `DELETE FROM expenses WHERE id = $1`
	_, err := er.conn.Exec(ctx, query, id)
	return err
}

func (er *expenseRepo) GetLast6MonthsExpense(ctx context.Context) ([]float64, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0) as monthly_expense
		FROM expenses 
		WHERE date >= CURRENT_DATE - INTERVAL '6 months'
		GROUP BY DATE_TRUNC('month', date)
		ORDER BY DATE_TRUNC('month', date)
	`
	rows, err := er.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []float64
	for rows.Next() {
		var amount float64
		err := rows.Scan(&amount)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, amount)
	}

	return expenses, nil
}
