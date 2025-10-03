.PHONY: run build test clean help

# Varsayılan komut
.DEFAULT_GOAL := help

## run: Uygulamayı çalıştır
run:
	@go run cmd/api/main.go

## dev: Developer modunda çalıştır (hot reload)
dev:
	@if [ -f .env ]; then export $$(cat .env | grep -v '^#' | xargs); fi && ./dev.sh

## build: Uygulamayı derle
build:
	@echo "Uygulama derleniyor..."
	@go build -o bin/api cmd/api/main.go
	@echo "Derleme tamamlandı: bin/api"

## test: Testleri çalıştır
test:
	@go test -v ./...

## clean: Derleme dosyalarını temizle
clean:
	@rm -rf bin/
	@echo "Temizleme tamamlandı"

## deps: Bağımlılıkları yükle
deps:
	@go mod download
	@go mod tidy

## help: Yardım mesajını göster
help:
	@echo "Kullanılabilir komutlar:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

