package services

import (
	"context"
	"kobi-forecast/models"
	"kobi-forecast/repositories"
	"time"
)

type IncomeService struct {
	incomeRepo repositories.IncomeRepository
}

func NewIncomeService(incomeRepo repositories.IncomeRepository) *IncomeService {
	return &IncomeService{
		incomeRepo: incomeRepo,
	}
}

func (is *IncomeService) GetIncomes(ctx context.Context) ([]models.Income, error) {
	return is.incomeRepo.GetIncomes(ctx)
}

func (is *IncomeService) GetIncomesByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Income, error) {
	return is.incomeRepo.GetIncomesByDateRange(ctx, startDate, endDate)
}

func (is *IncomeService) CreateIncome(ctx context.Context, income models.Income) error {
	income.CreatedAt = time.Now()
	income.UpdatedAt = time.Now()
	return is.incomeRepo.CreateIncome(ctx, income)
}

func (is *IncomeService) UpdateIncome(ctx context.Context, income models.Income) error {
	income.UpdatedAt = time.Now()
	return is.incomeRepo.UpdateIncome(ctx, income)
}

func (is *IncomeService) DeleteIncome(ctx context.Context, id int) error {
	return is.incomeRepo.DeleteIncome(ctx, id)
}

func (is *IncomeService) GetMonthlyAverage(ctx context.Context) (float64, error) {
	// Son 6 ayın verilerini al
	last6Months, err := is.incomeRepo.GetLast6MonthsIncome(ctx)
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
