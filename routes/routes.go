package routes

import (
	"kobi-forecast/controllers"
	"kobi-forecast/pkg/rapidapi"
	"kobi-forecast/repositories"
	"kobi-forecast/services"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

func RegisterRoutes(mux *http.ServeMux, conn *pgx.Conn) {
	// Repository'leri oluştur
	incomeRepo := repositories.NewIncomeRepository(conn)
	expenseRepo := repositories.NewExpenseRepository(conn)
	forecastRepo := repositories.NewForecastRepository(conn)

	// RapidAPI client'ı oluştur
	rapidapiKey := os.Getenv("RAPIDAPI_KEY")
	if rapidapiKey == "" {
		log.Fatal("RAPIDAPI_KEY environment variable gerekli")
	}
	rapidapiClient := rapidapi.NewClient(rapidapiKey)

	// Service'leri oluştur
	incomeService := services.NewIncomeService(incomeRepo)
	expenseService := services.NewExpenseService(expenseRepo)
	forecastService := services.NewForecastService(incomeRepo, expenseRepo, forecastRepo, rapidapiClient)

	// Controller'ları oluştur
	incomeController := controllers.NewIncomeController(incomeService)
	expenseController := controllers.NewExpenseController(expenseService)
	forecastController := controllers.NewForecastController(forecastService)

	// Ana sayfa
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Kobi Forecast API - Hot Reload Çalışıyor! 🔥"))
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Income routes
	mux.HandleFunc("/api/v1/incomes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			incomeController.GetIncomes(w, r)
		case http.MethodPost:
			incomeController.CreateIncome(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/incomes/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			incomeController.UpdateIncome(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/incomes/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			incomeController.DeleteIncome(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/incomes/monthly-average", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			incomeController.GetMonthlyAverage(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Expense routes
	mux.HandleFunc("/api/v1/expenses", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			expenseController.GetExpenses(w, r)
		case http.MethodPost:
			expenseController.CreateExpense(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/expenses/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			expenseController.UpdateExpense(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/expenses/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			expenseController.DeleteExpense(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/expenses/monthly-average", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			expenseController.GetMonthlyAverage(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Forecast routes
	mux.HandleFunc("/api/v1/forecast/generate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			forecastController.GenerateForecast(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/forecast", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forecastController.GetForecasts(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/forecast/summary", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forecastController.GetForecastSummary(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

}
