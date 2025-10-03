#!/bin/bash

# Developer script - Hot reload için

echo "🚀 Developer modu başlatılıyor..."

# Önce mevcut process'leri temizle
pkill -f "go run cmd/api/main.go" 2>/dev/null || true
lsof -ti:8080 | xargs kill -9 2>/dev/null || true

# Sunucuyu başlat
echo "📡 Sunucu başlatılıyor..."
go run cmd/api/main.go &
SERVER_PID=$!

# Dosya değişikliklerini izle
echo "👀 Dosya değişiklikleri izleniyor..."
fswatch -o . --include='.*\.go$' | while read; do
    echo "🔄 Dosya değişti, sunucu yeniden başlatılıyor..."
    
    # Mevcut sunucuyu durdur
    kill $SERVER_PID 2>/dev/null || true
    lsof -ti:8080 | xargs kill -9 2>/dev/null || true
    
    # Kısa bekle
    sleep 1
    
    # Yeni sunucuyu başlat
    echo "🚀 Sunucu yeniden başlatılıyor..."
    go run cmd/api/main.go &
    SERVER_PID=$!
done


