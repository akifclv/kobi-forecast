package controllers

import (
	"encoding/json"
	"kobi-forecast/models"
	"kobi-forecast/pkg/httpx"
	"kobi-forecast/services"
	"net/http"
	"strconv"
)

type IncomeController struct {
	incomeService *services.IncomeService
}

func NewIncomeController(incomeService *services.IncomeService) *IncomeController {
	return &IncomeController{
		incomeService: incomeService,
	}
}

func (ic *IncomeController) GetIncomes(w http.ResponseWriter, r *http.Request) {
	incomes, err := ic.incomeService.GetIncomes(r.Context())
	if err != nil {
		httpx.Error(w, "Gelirler alınamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, incomes, "Gelirler başarıyla alındı")
}

func (ic *IncomeController) CreateIncome(w http.ResponseWriter, r *http.Request) {
	var income models.Income
	if err := json.NewDecoder(r.Body).Decode(&income); err != nil {
		httpx.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}

	if err := ic.incomeService.CreateIncome(r.Context(), income); err != nil {
		httpx.Error(w, "Gelir oluşturulamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, income, "Gelir başarıyla oluşturuldu")
}

func (ic *IncomeController) UpdateIncome(w http.ResponseWriter, r *http.Request) {
	var income models.Income
	if err := json.NewDecoder(r.Body).Decode(&income); err != nil {
		httpx.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}

	if err := ic.incomeService.UpdateIncome(r.Context(), income); err != nil {
		httpx.Error(w, "Gelir güncellenemedi: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, income, "Gelir başarıyla güncellendi")
}

func (ic *IncomeController) DeleteIncome(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		httpx.Error(w, "ID parametresi gerekli", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		httpx.Error(w, "Geçersiz ID formatı", http.StatusBadRequest)
		return
	}

	if err := ic.incomeService.DeleteIncome(r.Context(), id); err != nil {
		httpx.Error(w, "Gelir silinemedi: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, map[string]int{"id": id}, "Gelir başarıyla silindi")
}

func (ic *IncomeController) GetMonthlyAverage(w http.ResponseWriter, r *http.Request) {
	average, err := ic.incomeService.GetMonthlyAverage(r.Context())
	if err != nil {
		httpx.Error(w, "Aylık ortalama hesaplanamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, map[string]float64{"monthly_average": average}, "Aylık ortalama gelir alındı")
}
