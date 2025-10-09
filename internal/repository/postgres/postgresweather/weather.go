package postgresweather

import (
	"context"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/Malekpour99/Go-Weather-Report/pkg/errormsg"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *DB) GetAllWeathers(ctx context.Context) ([]models.Weather, error) {
	const op = "postgresweather.GetAllWeathers"
	var weathers []models.Weather

	result := r.conn.WithContext(ctx).
		Order("created_at DESC").
		Find(&weathers)

	if result.Error != nil {
		return nil, richerror.New(op).
			WithError(result.Error).
			WithMessage(errormsg.ErrorMsgCantScanQueryResult).
			WithKind(richerror.KindUnexpected)
	}

	return weathers, nil
}

func (r *DB) GetWeatherByID(ctx context.Context, id uuid.UUID) (*models.Weather, error) {
	const op = "postgresweather.GetWeatherByID"
	var weather models.Weather

	result := r.conn.WithContext(ctx).
		Where("id = ?", id).
		First(&weather)

	err := result.Error
	if err == gorm.ErrRecordNotFound {
		return nil, richerror.New(op).
			WithError(err).
			WithMessage(errormsg.ErrorMsgNotFound).
			WithKind(richerror.KindNotFound)
	}

	if err != nil {
		return nil, richerror.New(op).
			WithError(err).
			WithMessage(errormsg.ErrorMsgCantScanQueryResult).
			WithKind(richerror.KindUnexpected)
	}

	return &weather, nil
}

func (r *DB) UpsertWeather(ctx context.Context, weather *models.Weather) (*models.Weather, error) {
	const op = "postgresweather.CreateWeather"

	result := r.conn.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "city"}, {Name: "country"}},
		DoUpdates: clause.AssignmentColumns([]string{"temperature", "description", "humidity", "wind_speed", "fetched_at", "updated_at"}),
	}).Create(weather)

	if result.Error != nil {
		return nil, richerror.New(op).
			WithError(result.Error).
			WithMessage(errormsg.ErrorMsgCantInsert).
			WithKind(richerror.KindUnexpected)
	}

	return weather, nil
}
