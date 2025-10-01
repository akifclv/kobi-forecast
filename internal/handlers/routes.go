package handlers

import (
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", HealthCheck)
	mux.HandleFunc("/api/v1/forecast", ForecastHandler)
}

