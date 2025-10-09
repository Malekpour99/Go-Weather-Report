package postgresweather

import (
	"context"
	"fmt"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *DB) GetAllWeathers(ctx context.Context) ([]models.Weather, error) {
	var weathers []models.Weather

	result := r.conn.WithContext(ctx).
		Order("created_at DESC").
		Find(&weathers)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve weather records: %w", result.Error)
	}

	return weathers, nil
}

func (r *DB) GetWeatherByID(ctx context.Context, id uuid.UUID) (*models.Weather, error) {
	var weather models.Weather

	result := r.conn.WithContext(ctx).
		Where("id = ?", id).
		First(&weather)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("weather record not found")
	}

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get weather record: %w", result.Error)
	}

	return &weather, nil
}
