package httpx

import (
	"encoding/json"
	"net/http"
)

// Response yapısı
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// Success başarılı response döndürür
func Success(w http.ResponseWriter, data interface{}, message string) {
	response := Response{
		Success: true,
		Data:    data,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Error hata response döndürür
func Error(w http.ResponseWriter, message string, statusCode int) {
	response := Response{
		Success: false,
		Data:    nil,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

