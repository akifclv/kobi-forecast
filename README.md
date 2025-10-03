# 🏢 KOBİ Forecast API

KOBİ'lerin aylık gelir-gider analizi ve 6 aylık mali durum tahmini yapan AI destekli REST API.

## 🚀 Özellikler

- **Gelir Yönetimi**: Aylık gelir kayıtları ve analizi
- **Gider Yönetimi**: Aylık gider kayıtları ve analizi  
- **AI Tahmin Sistemi**: RapidAPI ile makine öğrenmesi tabanlı tahminler
- **Fallback Sistem**: AI başarısız olduğunda matematiksel tahmin
- **Supabase Entegrasyonu**: PostgreSQL veritabanı desteği
- **RESTful API**: Modern HTTP endpoint'leri

## 🏗️ Teknoloji Stack

### Backend
- **Go 1.23** - Ana programlama dili
- **Gin/HTTP** - Web framework
- **PostgreSQL** - Veritabanı (Supabase)
- **pgx/v5** - PostgreSQL driver

### AI & Tahmin
- **RapidAPI Predict7** - Makine öğrenmesi tahminleri
- **Matematiksel Algoritma** - Fallback tahmin sistemi
- **Trend Analizi** - Geçmiş veri analizi

### DevOps
- **Air** - Hot reload development
- **Make** - Build automation
- **Docker** - Containerization (opsiyonel)


### 1. Gereksinimler
- Go 1.23+
- RapidAPI hesabı


### 3. Bağımlılıkları Yükle
```bash
go mod download
```

### 5. Uygulamayı Başlat
```bash
# Development mode (hot reload)
make dev

# Production mode
go run cmd/api/main.go
```





```
### 4️⃣ Uygulamayı Başlat
```bash
# Bağımlılıkları yükle
go mod download

# Uygulamayı başlat
go run cmd/api/main.go
```

### 5️⃣ Test Et
```bash
# Health check
curl http://localhost:8080/health

# Gelir ekle
curl -X POST http://localhost:8080/api/v1/incomes \
  -H "Content-Type: application/json" \
  -d '{"amount": 50000, "description": "Test Gelir", "category": "sales", "date": "2024-01-15T00:00:00Z"}'

# Tahmin oluştur
curl -X POST http://localhost:8080/api/v1/forecast/generate \
  -H "Content-Type: application/json" \
  -d '{
    "monthly_income": 50000,
    "monthly_expense": 30000,
    "last_6_months_income": [45000, 48000, 52000, 49000, 51000, 53000],
    "last_6_months_expense": [28000, 29000, 31000, 29500, 30500, 30000]
  }'
```

## 🔧 Environment Variables

### Gerekli Değişkenler
```bash
# Veritabanı bağlantısı (ZORUNLU)
DATABASE_URL=postgresql://postgres:Mamo00112233@db.wciyyalpwghvkcyeeosa.supabase.co:5432/postgres

# RapidAPI Key (ZORUNLU)
RAPIDAPI_KEY=2203435965msh7c3c1f7c73ecd05p1dce2cjsnf1e0a423072b
```



## 📊 Tahmin Algoritması

### 🤖 AI Tahmin Sistemi (RapidAPI)
1. **Veri Hazırlama**: Son 6 ayın gelir/gider verileri
2. **API Çağrısı**: RapidAPI Predict7 servisine gönderim
3. **Makine Öğrenmesi**: AI modeli ile tahmin oluşturma
4. **Sonuç İşleme**: 6 aylık tahminlerin döndürülmesi

### 📈 Fallback Matematiksel Algoritma
RapidAPI quota aşıldığında devreye girer:

1. **Ortalama Hesaplama**:
   ```
   avg_income = Σ(last_6_months_income) / 6
   avg_expense = Σ(last_6_months_expense) / 6
   ```

2. **Trend Analizi**:
   ```
   recent_3_months = (month_4 + month_5 + month_6) / 3
   old_3_months = (month_1 + month_2 + month_3) / 3
   trend = (recent_3_months - old_3_months) / old_3_months
   ```

3. **Tahmin Formülü**:
   ```
   prediction = avg * (1 + trend * month_factor) * variation
   ```

## 🚀 API Endpoints

### Ana Endpoints

#### 1. Gelir Yönetimi

**Gelir Ekleme**
```http
POST /api/v1/incomes
Content-Type: application/json

{
  "amount": 50000,
  "description": "Aylık satış geliri",
  "category": "sales",
  "date": "2024-01-15T00:00:00Z"
}
```

**Gelir Listeleme**
```http
GET /api/v1/incomes
```

**Gelir Güncelleme**
```http
PUT /api/v1/incomes/update
Content-Type: application/json

{
  "id": 1,
  "amount": 55000,
  "description": "Güncellenmiş gelir",
  "category": "sales",
  "date": "2024-01-15T00:00:00Z"
}
```

**Gelir Silme**
```http
DELETE /api/v1/incomes/delete?id=1
```

**Aylık Ortalama Gelir**
```http
GET /api/v1/incomes/monthly-average
```

#### 2. Gider Yönetimi

**Gider Ekleme**
```http
POST /api/v1/expenses
Content-Type: application/json

{
  "amount": 30000,
  "description": "Aylık kira ödemesi",
  "category": "rent",
  "date": "2024-01-15T00:00:00Z"
}
```

**Gider Listeleme**
```http
GET /api/v1/expenses
```

**Gider Güncelleme**
```http
PUT /api/v1/expenses/update
Content-Type: application/json

{
  "id": 1,
  "amount": 32000,
  "description": "Güncellenmiş gider",
  "category": "rent",
  "date": "2024-01-15T00:00:00Z"
}
```

**Gider Silme**
```http
DELETE /api/v1/expenses/delete?id=1
```

**Aylık Ortalama Gider**
```http
GET /api/v1/expenses/monthly-average
```

#### 3. Tahmin Sistemi

**6 Aylık Tahmin Oluşturma**
```http
POST /api/v1/forecast/generate
Content-Type: application/json

{
  "monthly_income": 50000,
  "monthly_expense": 30000,
  "last_6_months_income": [45000, 48000, 52000, 49000, 51000, 53000],
  "last_6_months_expense": [28000, 29000, 31000, 29500, 30500, 30000]
}
```

**Tahminleri Listeleme**
```http
GET /api/v1/forecast
```

**Tahmin Özeti**
```http
GET /api/v1/forecast/summary
```

### Response Format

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

## 🧪 Test Senaryoları

### 1. Gelir/Gider Ekleme
```bash
# Gelir ekle
curl -X POST http://localhost:8080/api/v1/incomes \
  -H "Content-Type: application/json" \
  -d '{"amount": 50000, "description": "Test Gelir", "category": "sales", "date": "2024-01-15T00:00:00Z"}'

# Gider ekle  
curl -X POST http://localhost:8080/api/v1/expenses \
  -H "Content-Type: application/json" \
  -d '{"amount": 30000, "description": "Test Gider", "category": "rent", "date": "2024-01-15T00:00:00Z"}'
```

### 2. Tahmin Oluşturma
```bash
curl -X POST http://localhost:8080/api/v1/forecast/generate \
  -H "Content-Type: application/json" \
  -d '{
    "monthly_income": 50000,
    "monthly_expense": 30000,
    "last_6_months_income": [45000, 48000, 52000, 49000, 51000, 53000],
    "last_6_months_expense": [28000, 29000, 31000, 29500, 30500, 30000]
  }'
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

## 🐛 Troubleshooting

### Yaygın Sorunlar

1. **DATABASE_URL hatası**
   ```bash
   # Supabase connection string'i kontrol et
   export DATABASE_URL="postgresql://postgres:password@db.project.supabase.co:5432/postgres"
   ```

2. **RapidAPI quota aşıldı**
   - Sistem otomatik olarak matematiksel tahmine geçer
   - RapidAPI plan'ını yükselt

3. **Tablolar bulunamıyor**
   - Supabase SQL Editor'da `database/schema.sql` çalıştır

4. **Environment variables hatası**
   ```bash
   # .env dosyasını oluştur
   cp env.example .env
   # Gerçek değerlerinizi girin
   ```

## 📞 Destek

- **Issues**: GitHub Issues
- **Email**: support@kobi-forecast.com
- **Documentation**: Bu README dosyası

---

**⚠️ ÖNEMLİ**: `.env` dosyasını oluşturmayı ve gerekli environment variable'ları ayarlamayı unutma!