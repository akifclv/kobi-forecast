package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kobi-forecast/internal/config"
	"kobi-forecast/internal/handlers"
	"kobi-forecast/internal/middleware"
)

func main() {
	// Konfigürasyon yükleme
	cfg := config.Load()

	// Router ve middleware kurulumu
	mux := http.NewServeMux()
	
	// Middleware'leri uygula
	handler := middleware.Logger(mux)
	handler = middleware.CORS(handler)
	handler = middleware.Recovery(handler)

	// Route'ları kaydet
	handlers.RegisterRoutes(mux)

	// HTTP sunucusu
	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown için
	go func() {
		log.Printf("Server başlatılıyor: %s", cfg.ServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server başlatılamadı: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server kapatılıyor...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server kapatılamadı: %v", err)
	}

	log.Println("Server kapatıldı")
}

