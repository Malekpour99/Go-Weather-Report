package models

import (
	"time"

	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Weather struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	City        string    `gorm:"type:varchar(120);not null;uniqueIndex:idx_city_country"`
	Country     string    `gorm:"type:varchar(60);not null;uniqueIndex:idx_city_country"`
	Temperature float64   `gorm:"not null"`
	Description string    `gorm:"type:varchar(255)"`
	Humidity    int       `gorm:"not null"`
	WindSpeed   float64   `gorm:"not null"`
	FetchedAt   time.Time
	CreatedAt   time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"not null;autoUpdateTime"`
}

// Hook to set UUID before creating a record, if not existing
func (w *Weather) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}

func (w *Weather) ToResponse() schemata.WeatherResponse {
	return schemata.WeatherResponse{
		ID:          w.ID,
		City:        w.City,
		Country:     w.Country,
		Temperature: w.Temperature,
		Description: w.Description,
		Humidity:    w.Humidity,
		WindSpeed:   w.WindSpeed,
		FetchedAt:   w.FetchedAt,
	}
}
