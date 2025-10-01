# KOBI Forecast - Go Backend

Go ile yazılmış modern bir backend API uygulaması.

## Proje Yapısı

```
kobi-forecast/
├── cmd/
│   └── api/
│       └── main.go           # Ana uygulama giriş noktası
├── internal/
│   ├── config/               # Konfigürasyon yönetimi
│   ├── handlers/             # HTTP handler'ları
│   ├── middleware/           # Middleware'ler
│   └── models/               # Veri modelleri
├── .env.example              # Örnek environment dosyası
├── .gitignore
├── Makefile                  # Yardımcı komutlar
└── go.mod
```

## Kurulum

1. Bağımlılıkları yükle:
```bash
make deps
```

2. `.env` dosyası oluştur:
```bash
cp .env.example .env
```

3. Uygulamayı çalıştır:
```bash
make run
```

## Kullanılabilir Komutlar

- `make run` - Uygulamayı çalıştır
- `make build` - Uygulamayı derle
- `make test` - Testleri çalıştır
- `make clean` - Derleme dosyalarını temizle
- `make deps` - Bağımlılıkları yükle
- `make help` - Yardım mesajını göster

## API Endpoints

- `GET /health` - Servis durumu kontrolü
- `GET /api/v1/forecast` - Tahmin verilerini getir
- `POST /api/v1/forecast` - Yeni tahmin oluştur

## Özellikler

- ✅ Clean Architecture
- ✅ Graceful Shutdown
- ✅ CORS desteği
- ✅ Logger middleware
- ✅ Panic recovery
- ✅ Environment-based configuration
- ✅ Modern Go HTTP router (Go 1.22+)

## Geliştirme

Uygulama `http://localhost:8080` adresinde çalışır.

