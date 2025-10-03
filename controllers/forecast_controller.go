package controllers

import (
	"encoding/json"
	"kobi-forecast/models"
	"kobi-forecast/pkg/httpx"
	"kobi-forecast/services"
	"net/http"
)

type ForecastController struct {
	forecastService *services.ForecastService
}

func NewForecastController(forecastService *services.ForecastService) *ForecastController {
	return &ForecastController{
		forecastService: forecastService,
	}
}

func (fc *ForecastController) GenerateForecast(w http.ResponseWriter, r *http.Request) {
	var request models.ForecastRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}

	// Validasyon
	if request.MonthlyIncome <= 0 || request.MonthlyExpense <= 0 {
		httpx.Error(w, "Aylık gelir ve gider pozitif olmalıdır", http.StatusBadRequest)
		return
	}

	if len(request.Last6MonthsIncome) != 6 || len(request.Last6MonthsExpense) != 6 {
		httpx.Error(w, "Son 6 ayın verileri eksik", http.StatusBadRequest)
		return
	}

	response, err := fc.forecastService.GenerateForecast(r.Context(), request)
	if err != nil {
		httpx.Error(w, "Tahmin oluşturulamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, response, "6 aylık tahmin başarıyla oluşturuldu")
}

func (fc *ForecastController) GetForecasts(w http.ResponseWriter, r *http.Request) {
	forecasts, err := fc.forecastService.GetForecasts(r.Context())
	if err != nil {
		httpx.Error(w, "Tahminler alınamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, forecasts, "Tahminler başarıyla alındı")
}

func (fc *ForecastController) GetForecastSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := fc.forecastService.GetForecastSummary(r.Context())
	if err != nil {
		httpx.Error(w, "Tahmin özeti alınamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, summary, "Tahmin özeti başarıyla alındı")
}
