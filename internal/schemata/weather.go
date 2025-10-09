package schemata

import (
	"time"

	"github.com/google/uuid"
)

type WeatherResponse struct {
	ID          uuid.UUID `json:"id"`
	City        string    `json:"city"`
	Country     string    `json:"country"`
	Temperature float64   `json:"temperature"`
	Description string    `json:"description"`
	Humidity    int       `json:"humidity"`
	WindSpeed   float64   `json:"wind_speed"`
	FetchedAt   time.Time `json:"fetched_at"`
}
