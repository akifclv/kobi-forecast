package handlers

import (
	"encoding/json"
	"net/http"

	"kobi-forecast/internal/models"
)

func ForecastHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetForecast(w, r)
	case http.MethodPost:
		CreateForecast(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetForecast(w http.ResponseWriter, r *http.Request) {
	// Örnek forecast verisi
	forecast := models.Forecast{
		ID:          "1",
		Period:      "2025-Q1",
		Value:       1000000,
		Category:    "Satış",
		Description: "Örnek tahmin verisi",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(forecast)
}

func CreateForecast(w http.ResponseWriter, r *http.Request) {
	var forecast models.Forecast
	
	if err := json.NewDecoder(r.Body).Decode(&forecast); err != nil {
		http.Error(w, "Geçersiz istek verisi", http.StatusBadRequest)
		return
	}

	// Burada veritabanına kaydetme işlemi yapılabilir
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(forecast)
}

