package controllers

import (
	"encoding/json"
	"kobi-forecast/models"
	"kobi-forecast/pkg/httpx"
	"kobi-forecast/services"
	"net/http"
	"strconv"
)

type ExpenseController struct {
	expenseService *services.ExpenseService
}

func NewExpenseController(expenseService *services.ExpenseService) *ExpenseController {
	return &ExpenseController{
		expenseService: expenseService,
	}
}

func (ec *ExpenseController) GetExpenses(w http.ResponseWriter, r *http.Request) {
	expenses, err := ec.expenseService.GetExpenses(r.Context())
	if err != nil {
		httpx.Error(w, "Giderler alınamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, expenses, "Giderler başarıyla alındı")
}

func (ec *ExpenseController) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var expense models.Expense
	if err := json.NewDecoder(r.Body).Decode(&expense); err != nil {
		httpx.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}

	if err := ec.expenseService.CreateExpense(r.Context(), expense); err != nil {
		httpx.Error(w, "Gider oluşturulamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, expense, "Gider başarıyla oluşturuldu")
}

func (ec *ExpenseController) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	var expense models.Expense
	if err := json.NewDecoder(r.Body).Decode(&expense); err != nil {
		httpx.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}

	if err := ec.expenseService.UpdateExpense(r.Context(), expense); err != nil {
		httpx.Error(w, "Gider güncellenemedi: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, expense, "Gider başarıyla güncellendi")
}

func (ec *ExpenseController) DeleteExpense(w http.ResponseWriter, r *http.Request) {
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

	if err := ec.expenseService.DeleteExpense(r.Context(), id); err != nil {
		httpx.Error(w, "Gider silinemedi: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, map[string]int{"id": id}, "Gider başarıyla silindi")
}

func (ec *ExpenseController) GetMonthlyAverage(w http.ResponseWriter, r *http.Request) {
	average, err := ec.expenseService.GetMonthlyAverage(r.Context())
	if err != nil {
		httpx.Error(w, "Aylık ortalama hesaplanamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.Success(w, map[string]float64{"monthly_average": average}, "Aylık ortalama gider alındı")
}
