package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kobi-forecast/configs"
	"kobi-forecast/middlewares"
	"kobi-forecast/routes"

	"github.com/jackc/pgx/v5"
)

func main() {
	// Konfigürasyon yükleme
	cfg := configs.Load()

	// Veritabanı bağlantısı - Sadece uzaktan bağlantı
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable gerekli")
	}

	conn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("Veritabanı bağlantısı kurulamadı: %v", err)
	}
	defer conn.Close(context.Background())

	// Bağlantıyı test et
	var version string
	if err := conn.QueryRow(context.Background(), "SELECT version()").Scan(&version); err != nil {
		log.Fatalf("Veritabanı test sorgusu başarısız: %v", err)
	}

	log.Printf("✅ Supabase bağlantısı başarılı: %s", version)

	// Router kurulumu
	mux := http.NewServeMux()

	// Route'ları kaydet
	routes.RegisterRoutes(mux, conn)

	// Middleware'leri uygula
	handler := middlewares.Chain(
		middlewares.CORS,
		middlewares.RateLimiterMiddleware(100, time.Minute), // 100 istek/dakika
	)(mux)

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
