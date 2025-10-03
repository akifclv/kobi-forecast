package services

import (
	"context"
	"kobi-forecast/models"
	"kobi-forecast/repositories"
	"time"
)

type ExpenseService struct {
	expenseRepo repositories.ExpenseRepository
}

func NewExpenseService(expenseRepo repositories.ExpenseRepository) *ExpenseService {
	return &ExpenseService{
		expenseRepo: expenseRepo,
	}
}

func (es *ExpenseService) GetExpenses(ctx context.Context) ([]models.Expense, error) {
	return es.expenseRepo.GetExpenses(ctx)
}

func (es *ExpenseService) GetExpensesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Expense, error) {
	return es.expenseRepo.GetExpensesByDateRange(ctx, startDate, endDate)
}

func (es *ExpenseService) CreateExpense(ctx context.Context, expense models.Expense) error {
	expense.CreatedAt = time.Now()
	expense.UpdatedAt = time.Now()
	return es.expenseRepo.CreateExpense(ctx, expense)
}

func (es *ExpenseService) UpdateExpense(ctx context.Context, expense models.Expense) error {
	expense.UpdatedAt = time.Now()
	return es.expenseRepo.UpdateExpense(ctx, expense)
}

func (es *ExpenseService) DeleteExpense(ctx context.Context, id int) error {
	return es.expenseRepo.DeleteExpense(ctx, id)
}

func (es *ExpenseService) GetMonthlyAverage(ctx context.Context) (float64, error) {
	// Son 6 ayın verilerini al
	last6Months, err := es.expenseRepo.GetLast6MonthsExpense(ctx)
	if err != nil {
		return 0, err
	}

	if len(last6Months) == 0 {
		return 0, nil
	}

	var total float64
	for _, amount := range last6Months {
		total += amount
	}

	return total / float64(len(last6Months)), nil
}
