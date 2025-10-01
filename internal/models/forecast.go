package models

type Forecast struct {
	ID          string  `json:"id"`
	Period      string  `json:"period"`
	Value       float64 `json:"value"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
}

