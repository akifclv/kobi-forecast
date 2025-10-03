package rapidapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

type PredictionRequest struct {
	Data    []float64 `json:"data"`
	Horizon int       `json:"horizon"`
	Cls     []float64 `json:"cls"`
}

type PredictionResponse struct {
	Predictions []float64          `json:"predictions,omitempty"`
	Quantiles   map[string]float64 `json:"quantiles,omitempty"`
	Confidence  []float64          `json:"confidence,omitempty"`
	Error       string             `json:"error,omitempty"`
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: "https://predict7.p.rapidapi.com/",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Predict(ctx context.Context, data []float64, horizon int) (*PredictionResponse, error) {
	request := PredictionRequest{
		Data:    data,
		Horizon: horizon,
		Cls:     []float64{0.2, 0.5, 0.8, 1.0}, // Confidence levels
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("request marshal error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("request creation error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-rapidapi-key", c.apiKey)
	req.Header.Set("x-rapidapi-host", "predict7.p.rapidapi.com")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request execution error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("response read error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var response PredictionResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("response unmarshal error: %w", err)
	}

	// Response validation ve quantiles'den predictions oluşturma
	if len(response.Predictions) == 0 && len(response.Quantiles) > 0 {
		// Quantiles'den predictions array'i oluştur
		response.Predictions = make([]float64, horizon)
		for i := 0; i < horizon; i++ {
			// Ortalama değeri kullan (0.5 quantile)
			if val, exists := response.Quantiles["0.5"]; exists {
				response.Predictions[i] = val
			} else {
				// Eğer 0.5 yoksa ilk değeri al
				for _, v := range response.Quantiles {
					response.Predictions[i] = v
					break
				}
			}
		}
	}

	if len(response.Predictions) == 0 {
		return nil, fmt.Errorf("API'den tahmin alınamadı: %s", string(body))
	}

	return &response, nil
}
