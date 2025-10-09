package postgresweather

import (
	"context"
	"fmt"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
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
