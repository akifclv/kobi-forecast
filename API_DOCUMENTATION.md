# 📚 KOBİ Forecast API - Detaylı Dokümantasyon

## 🎯 API Genel Bakış

KOBİ Forecast API, işletmelerin finansal verilerini yönetmelerine ve gelecek 6 aylık mali durumlarını tahmin etmelerine olanak sağlayan RESTful bir servistir.

### Temel Özellikler
- ✅ Gelir/Gider yönetimi
- ✅ AI destekli tahmin sistemi
- ✅ Matematiksel fallback algoritması
- ✅ Supabase PostgreSQL entegrasyonu
- ✅ Rate limiting ve güvenlik

## 🏗️ Mimari Yapı

### MVC + Service Pattern
```
Controller Layer    → HTTP isteklerini işler
Service Layer       → İş mantığı ve RapidAPI entegrasyonu
Repository Layer    → Veritabanı işlemleri
Model Layer         → Veri yapıları
```

### Teknoloji Stack
- **Backend**: Go 1.23, HTTP Router
- **Database**: PostgreSQL (Supabase)
- **AI**: RapidAPI Predict7
- **DevOps**: Air (hot reload), Make

## 🔧 Kurulum ve Konfigürasyon

### 1. Environment Variables
```bash
# ZORUNLU
DATABASE_URL=postgresql://postgres:password@db.project.supabase.co:5432/postgres
RAPIDAPI_KEY=your_rapidapi_key_here

# OPSİYONEL
SERVER_ADDRESS=:8080
LOG_LEVEL=info
```

### 2. Veritabanı Kurulumu
```sql
-- Supabase SQL Editor'da çalıştır
-- database/schema.sql dosyasının içeriği
```

### 3. Uygulama Başlatma
```bash
# Development
make dev

# Production
go run cmd/api/main.go
```

## 📊 Tahmin Algoritması Detayları

### 🤖 AI Tahmin Sistemi (RapidAPI)

#### Çalışma Prensibi
1. **Veri Hazırlama**: Son 6 ayın gelir/gider verileri
2. **API Çağrısı**: RapidAPI Predict7 servisine POST isteği
3. **Makine Öğrenmesi**: AI modeli ile pattern analizi
4. **Sonuç İşleme**: 6 aylık tahminlerin döndürülmesi

#### API Request Format
```json
{
  "data": [45000, 48000, 52000, 49000, 51000, 53000],
  "horizon": 6,
  "cls": [0.2, 0.5, 0.8, 1.0]
}
```

#### API Response Format
```json
{
  "quantiles": {
    "0.2": 58730.48,
    "0.5": 64970.07,
    "0.8": 71762.02,
    "1.0": 84355.83
  }
}
```

### 📈 Fallback Matematiksel Algoritma

RapidAPI quota aşıldığında devreye girer:

#### 1. Ortalama Hesaplama
```go
avg_income = Σ(last_6_months_income) / 6
avg_expense = Σ(last_6_months_expense) / 6
```

#### 2. Trend Analizi
```go
recent_3_months = (month_4 + month_5 + month_6) / 3
old_3_months = (month_1 + month_2 + month_3) / 3
trend = (recent_3_months - old_3_months) / old_3_months
```

#### 3. Tahmin Formülü
```go
prediction = avg * (1 + trend * month_factor) * variation
```

#### Güven Seviyeleri
- **AI Tahmin**: 0.8 (Yüksek güven)
- **Matematiksel**: 0.7 (Orta güven)

## 🚀 API Endpoints Detayları

### Gelir Yönetimi

#### POST /api/v1/incomes
**Açıklama**: Yeni gelir kaydı oluşturur

**Request Body**:
```json
{
  "amount": 50000,
  "description": "Aylık satış geliri",
  "category": "sales",
  "date": "2024-01-15T00:00:00Z"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "amount": 50000,
    "description": "Aylık satış geliri",
    "category": "sales",
    "date": "2024-01-15T00:00:00Z",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  },
  "message": "Gelir başarıyla oluşturuldu"
}
```

#### GET /api/v1/incomes
**Açıklama**: Tüm gelir kayıtlarını listeler

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "amount": 50000,
      "description": "Aylık satış geliri",
      "category": "sales",
      "date": "2024-01-15T00:00:00Z",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "message": "Gelirler başarıyla alındı"
}
```

#### PUT /api/v1/incomes/update
**Açıklama**: Mevcut gelir kaydını günceller

**Request Body**:
```json
{
  "id": 1,
  "amount": 55000,
  "description": "Güncellenmiş gelir",
  "category": "sales",
  "date": "2024-01-15T00:00:00Z"
}
```

#### DELETE /api/v1/incomes/delete?id=1
**Açıklama**: Gelir kaydını siler

#### GET /api/v1/incomes/monthly-average
**Açıklama**: Aylık ortalama geliri hesaplar

**Response**:
```json
{
  "success": true,
  "data": {
    "monthly_average": 48500
  },
  "message": "Aylık ortalama gelir alındı"
}
```

### Gider Yönetimi

#### POST /api/v1/expenses
**Açıklama**: Yeni gider kaydı oluşturur

**Request Body**:
```json
{
  "amount": 30000,
  "description": "Aylık kira ödemesi",
  "category": "rent",
  "date": "2024-01-15T00:00:00Z"
}
```

#### GET /api/v1/expenses
**Açıklama**: Tüm gider kayıtlarını listeler

#### PUT /api/v1/expenses/update
**Açıklama**: Mevcut gider kaydını günceller

#### DELETE /api/v1/expenses/delete?id=1
**Açıklama**: Gider kaydını siler

#### GET /api/v1/expenses/monthly-average
**Açıklama**: Aylık ortalama gideri hesaplar

### Tahmin Sistemi

#### POST /api/v1/forecast/generate
**Açıklama**: 6 aylık mali durum tahmini oluşturur

**Request Body**:
```json
{
  "monthly_income": 50000,
  "monthly_expense": 30000,
  "last_6_months_income": [45000, 48000, 52000, 49000, 51000, 53000],
  "last_6_months_expense": [28000, 29000, 31000, 29500, 30500, 30000]
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "forecasts": [
      {
        "month": 6,
        "year": 2024,
        "predicted_income": 55000,
        "predicted_expense": 32000,
        "net_profit": 23000,
        "confidence": 0.8
      },
      {
        "month": 7,
        "year": 2024,
        "predicted_income": 56000,
        "predicted_expense": 32500,
        "net_profit": 23500,
        "confidence": 0.8
      }
    ],
    "summary": {
      "total_predicted_income": 330000,
      "total_predicted_expense": 195000,
      "total_net_profit": 135000,
      "average_monthly_profit": 22500
    }
  },
  "message": "6 aylık tahmin başarıyla oluşturuldu"
}
```

#### GET /api/v1/forecast
**Açıklama**: Mevcut tahminleri listeler

#### GET /api/v1/forecast/summary
**Açıklama**: Tahmin özet bilgilerini getirir

## 🔒 Güvenlik ve Rate Limiting

### Rate Limiting
- **Limit**: 100 istek/dakika
- **Window**: 1 dakika
- **Response**: 429 Too Many Requests

### CORS
- **Origin**: Tüm origin'lere açık
- **Methods**: GET, POST, PUT, DELETE
- **Headers**: Content-Type, Authorization

### Input Validation
- **Amount**: Pozitif sayı, maksimum 15 haneli
- **Date**: ISO 8601 format
- **Category**: Enum değerler
- **Description**: Maksimum 1000 karakter

## 📊 Veri Modelleri

### Income Model
```go
type Income struct {
    ID          int       `json:"id"`
    Amount      float64   `json:"amount"`
    Description string    `json:"description"`
    Category    string    `json:"category"`
    Date        time.Time `json:"date"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### Expense Model
```go
type Expense struct {
    ID          int       `json:"id"`
    Amount      float64   `json:"amount"`
    Description string    `json:"description"`
    Category    string    `json:"category"`
    Date        time.Time `json:"date"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### Forecast Model
```go
type Forecast struct {
    ID               int     `json:"id"`
    Month            int     `json:"month"`
    Year             int     `json:"year"`
    PredictedIncome  float64 `json:"predicted_income"`
    PredictedExpense float64 `json:"predicted_expense"`
    NetProfit        float64 `json:"net_profit"`
    Confidence       float64 `json:"confidence"`
    CreatedAt        time.Time `json:"created_at"`
    UpdatedAt        time.Time `json:"updated_at"`
}
```

## 🧪 Test Senaryoları

### 1. Temel CRUD Testleri
```bash
# Gelir ekleme
curl -X POST http://localhost:8080/api/v1/incomes \
  -H "Content-Type: application/json" \
  -d '{"amount": 50000, "description": "Test Gelir", "category": "sales", "date": "2024-01-15T00:00:00Z"}'

# Gelir listeleme
curl -X GET http://localhost:8080/api/v1/incomes

# Gelir güncelleme
curl -X PUT http://localhost:8080/api/v1/incomes/update \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "amount": 55000, "description": "Güncellenmiş Gelir", "category": "sales", "date": "2024-01-15T00:00:00Z"}'

# Gelir silme
curl -X DELETE http://localhost:8080/api/v1/incomes/delete?id=1
```

### 2. Tahmin Sistemi Testi
```bash
# Tahmin oluşturma
curl -X POST http://localhost:8080/api/v1/forecast/generate \
  -H "Content-Type: application/json" \
  -d '{
    "monthly_income": 50000,
    "monthly_expense": 30000,
    "last_6_months_income": [45000, 48000, 52000, 49000, 51000, 53000],
    "last_6_months_expense": [28000, 29000, 31000, 29500, 30500, 30000]
  }'

# Tahminleri listeleme
curl -X GET http://localhost:8080/api/v1/forecast

# Tahmin özeti
curl -X GET http://localhost:8080/api/v1/forecast/summary
```

## 🐛 Hata Kodları

### HTTP Status Codes
- **200**: Başarılı
- **400**: Geçersiz istek
- **404**: Kaynak bulunamadı
- **429**: Rate limit aşıldı
- **500**: Sunucu hatası

### Hata Response Format
```json
{
  "success": false,
  "data": null,
  "message": "Hata açıklaması"
}
```

### Yaygın Hatalar
1. **DATABASE_URL hatası**: Veritabanı bağlantı string'i kontrol edin
2. **RAPIDAPI_KEY hatası**: API key'inizi kontrol edin
3. **Quota aşıldı**: Sistem otomatik olarak matematiksel tahmine geçer
4. **Tablolar bulunamıyor**: Supabase'de schema.sql'i çalıştırın

## 📈 Performans Optimizasyonu

### Database
- **Connection Pooling**: pgx/v5 connection pool
- **Indexes**: Date ve category alanlarında indexler
- **Query Optimization**: N+1 problem önleme

### Caching
- **Forecast Results**: Tahmin sonuçları cache'lenir
- **Monthly Averages**: Aylık ortalamalar cache'lenir

### Rate Limiting
- **Per IP**: IP bazlı rate limiting
- **Per Endpoint**: Endpoint bazlı rate limiting

## 🔄 Deployment

### Development
```bash
# Hot reload ile geliştirme
make dev

# Test çalıştırma
go test ./...
```

### Production
```bash
# Binary oluşturma
go build -o kobi-forecast cmd/api/main.go

# Çalıştırma
./kobi-forecast
```

### Docker (Opsiyonel)
```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o kobi-forecast cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/kobi-forecast .
CMD ["./kobi-forecast"]
```

---

**⚠️ ÖNEMLİ**: Environment variables'ları ayarlamayı unutma! `.env` dosyasını oluştur ve gerekli değerleri gir.
