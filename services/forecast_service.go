package services

import (
	"context"
	"fmt"
	"kobi-forecast/models"
	"kobi-forecast/pkg/rapidapi"
	"kobi-forecast/repositories"
	"time"
)

type ForecastService struct {
	incomeRepo     repositories.IncomeRepository
	expenseRepo    repositories.ExpenseRepository
	forecastRepo   repositories.ForecastRepository
	rapidapiClient *rapidapi.Client
}

func NewForecastService(
	incomeRepo repositories.IncomeRepository,
	expenseRepo repositories.ExpenseRepository,
	forecastRepo repositories.ForecastRepository,
	rapidapiClient *rapidapi.Client,
) *ForecastService {
	return &ForecastService{
		incomeRepo:     incomeRepo,
		expenseRepo:    expenseRepo,
		forecastRepo:   forecastRepo,
		rapidapiClient: rapidapiClient,
	}
}

func (fs *ForecastService) GenerateForecast(ctx context.Context, request models.ForecastRequest) (*models.ForecastResponse, error) {
	// Son 6 ayın verilerini al
	last6MonthsIncome, err := fs.incomeRepo.GetLast6MonthsIncome(ctx)
	if err != nil {
		return nil, fmt.Errorf("gelir verileri alınamadı: %w", err)
	}

	last6MonthsExpense, err := fs.incomeRepo.GetLast6MonthsIncome(ctx)
	if err != nil {
		return nil, fmt.Errorf("gider verileri alınamadı: %w", err)
	}

	// Eğer veritabanında yeterli veri yoksa, kullanıcının verdiği verileri kullan
	if len(last6MonthsIncome) < 6 {
		last6MonthsIncome = request.Last6MonthsIncome
	}
	if len(last6MonthsExpense) < 6 {
		last6MonthsExpense = request.Last6MonthsExpense
	}

	// RapidAPI ile tahmin yap (tek API çağrısı)
	incomePredictions, err := fs.rapidapiClient.Predict(ctx, last6MonthsIncome, 6)
	if err != nil {
		// RapidAPI hatası durumunda fallback matematiksel tahmin kullan
		return fs.generateMathematicalForecast(ctx, request, last6MonthsIncome, last6MonthsExpense)
	}

	expensePredictions, err := fs.rapidapiClient.Predict(ctx, last6MonthsExpense, 6)
	if err != nil {
		// RapidAPI hatası durumunda fallback matematiksel tahmin kullan
		return fs.generateMathematicalForecast(ctx, request, last6MonthsIncome, last6MonthsExpense)
	}

	// Predictions array'lerini al
	var incomePreds, expensePreds []float64
	if len(incomePredictions.Predictions) >= 6 {
		incomePreds = incomePredictions.Predictions[:6]
	} else {
		// Yetersiz tahmin durumunda fallback
		return fs.generateMathematicalForecast(ctx, request, last6MonthsIncome, last6MonthsExpense)
	}

	if len(expensePredictions.Predictions) >= 6 {
		expensePreds = expensePredictions.Predictions[:6]
	} else {
		// Yetersiz tahmin durumunda fallback
		return fs.generateMathematicalForecast(ctx, request, last6MonthsIncome, last6MonthsExpense)
	}

	// Tahminleri veritabanına kaydet
	now := time.Now()
	var forecasts []models.Forecast
	var totalIncome, totalExpense, totalNetProfit float64

	for i := 0; i < 6; i++ {
		month := int(now.AddDate(0, i+1, 0).Month())
		year := now.AddDate(0, i+1, 0).Year()

		predictedIncome := incomePreds[i]
		predictedExpense := expensePreds[i]
		netProfit := predictedIncome - predictedExpense
		confidence := 0.8 // Varsayılan güven seviyesi

		forecast := models.Forecast{
			Month:            month,
			Year:             year,
			PredictedIncome:  predictedIncome,
			PredictedExpense: predictedExpense,
			NetProfit:        netProfit,
			Confidence:       confidence,
		}

		// Veritabanına kaydet
		if err := fs.forecastRepo.CreateForecast(ctx, forecast); err != nil {
			return nil, fmt.Errorf("tahmin kaydedilemedi: %w", err)
		}

		forecasts = append(forecasts, forecast)
		totalIncome += predictedIncome
		totalExpense += predictedExpense
		totalNetProfit += netProfit
	}

	// Özet bilgileri hesapla
	summary := models.ForecastSummary{
		TotalPredictedIncome:  totalIncome,
		TotalPredictedExpense: totalExpense,
		TotalNetProfit:        totalNetProfit,
		AverageMonthlyProfit:  totalNetProfit / 6,
	}

	return &models.ForecastResponse{
		Forecasts: forecasts,
		Summary:   summary,
	}, nil
}

func (fs *ForecastService) GetForecasts(ctx context.Context) ([]models.Forecast, error) {
	return fs.forecastRepo.GetForecasts(ctx)
}

func (fs *ForecastService) GetForecastSummary(ctx context.Context) (*models.ForecastSummary, error) {
	forecasts, err := fs.forecastRepo.GetForecasts(ctx)
	if err != nil {
		return nil, err
	}

	var totalIncome, totalExpense, totalNetProfit float64
	for _, forecast := range forecasts {
		totalIncome += forecast.PredictedIncome
		totalExpense += forecast.PredictedExpense
		totalNetProfit += forecast.NetProfit
	}

	summary := &models.ForecastSummary{
		TotalPredictedIncome:  totalIncome,
		TotalPredictedExpense: totalExpense,
		TotalNetProfit:        totalNetProfit,
		AverageMonthlyProfit:  totalNetProfit / float64(len(forecasts)),
	}

	return summary, nil
}

// generateMathematicalForecast - RapidAPI başarısız olduğunda kullanılan fallback fonksiyon
func (fs *ForecastService) generateMathematicalForecast(ctx context.Context, request models.ForecastRequest, last6MonthsIncome, last6MonthsExpense []float64) (*models.ForecastResponse, error) {
	// Son 6 ayın ortalaması
	var avgIncome, avgExpense float64
	for _, val := range last6MonthsIncome {
		avgIncome += val
	}
	avgIncome /= float64(len(last6MonthsIncome))

	for _, val := range last6MonthsExpense {
		avgExpense += val
	}
	avgExpense /= float64(len(last6MonthsExpense))

	// Trend hesaplama (son 3 ay vs ilk 3 ay)
	var incomeTrend, expenseTrend float64
	if len(last6MonthsIncome) >= 6 {
		recentIncome := (last6MonthsIncome[3] + last6MonthsIncome[4] + last6MonthsIncome[5]) / 3
		oldIncome := (last6MonthsIncome[0] + last6MonthsIncome[1] + last6MonthsIncome[2]) / 3
		incomeTrend = (recentIncome - oldIncome) / oldIncome

		recentExpense := (last6MonthsExpense[3] + last6MonthsExpense[4] + last6MonthsExpense[5]) / 3
		oldExpense := (last6MonthsExpense[0] + last6MonthsExpense[1] + last6MonthsExpense[2]) / 3
		expenseTrend = (recentExpense - oldExpense) / oldExpense
	}

	// 6 aylık tahmin oluştur
	now := time.Now()
	var forecasts []models.Forecast
	var totalIncome, totalExpense, totalNetProfit float64

	for i := 0; i < 6; i++ {
		month := int(now.AddDate(0, i+1, 0).Month())
		year := now.AddDate(0, i+1, 0).Year()

		// Trend uygula
		trendFactor := 1 + (incomeTrend * float64(i+1) / 6)
		incomePred := avgIncome * trendFactor

		// %5 rastgele varyasyon ekle
		variation := 0.95 + (0.1 * float64(i%3))
		incomePred *= variation

		// Gider tahmini
		trendFactor = 1 + (expenseTrend * float64(i+1) / 6)
		expensePred := avgExpense * trendFactor
		expensePred *= variation

		netProfit := incomePred - expensePred
		confidence := 0.7 // Matematiksel tahmin için daha düşük güven

		forecast := models.Forecast{
			Month:            month,
			Year:             year,
			PredictedIncome:  incomePred,
			PredictedExpense: expensePred,
			NetProfit:        netProfit,
			Confidence:       confidence,
		}

		// Veritabanına kaydet
		if err := fs.forecastRepo.CreateForecast(ctx, forecast); err != nil {
			return nil, fmt.Errorf("tahmin kaydedilemedi: %w", err)
		}

		forecasts = append(forecasts, forecast)
		totalIncome += incomePred
		totalExpense += expensePred
		totalNetProfit += netProfit
	}

	// Özet bilgileri hesapla
	summary := models.ForecastSummary{
		TotalPredictedIncome:  totalIncome,
		TotalPredictedExpense: totalExpense,
		TotalNetProfit:        totalNetProfit,
		AverageMonthlyProfit:  totalNetProfit / 6,
	}

	return &models.ForecastResponse{
		Forecasts: forecasts,
		Summary:   summary,
	}, nil
}
