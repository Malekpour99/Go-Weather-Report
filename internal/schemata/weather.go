package schemata

import (
	"time"

	"github.com/Malekpour99/Go-Weather-Report/pkg/pagination"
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

type AllWeathersRequest struct {
	*pagination.Pagination
}

type CreateWeatherRequest struct {
	CityName string `json:"city_name"`
	Country  string `json:"country"`
}

type UpdateWeatherRequest struct {
	Temperature *float64 `json:"temperature"`
	Description *string  `json:"description"`
	Humidity    *int     `json:"humidity"`
	WindSpeed   *float64 `json:"wind_speed"`
}

type LatestWeatherRequest struct {
	City string
}

// OpenWeatherMap API response structures
type OpenWeatherResponse struct {
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Sys struct {
		Country string `json:"country"`
	} `json:"sys"`
	Name string `json:"name"`
	Dt   int64  `json:"dt"`
}
