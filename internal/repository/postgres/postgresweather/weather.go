package postgresweather

import (
	"context"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/Malekpour99/Go-Weather-Report/pkg/errormsg"
	"github.com/Malekpour99/Go-Weather-Report/pkg/pagination"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *DB) GetAllWeathers(ctx context.Context, pagination *pagination.Pagination) ([]models.Weather, error) {
	const op = "postgresweather.GetAllWeathers"
	var weathers []models.Weather

	result := r.conn.WithContext(ctx).
		Order("created_at DESC")

	if pagination.Page > 0 && pagination.PageSize > 0 {
		result = result.
			Limit(pagination.PageSize).
			Offset((pagination.Page - 1) * pagination.PageSize)
	}

	result = result.Find(&weathers)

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

func (r *DB) CreateWeather(ctx context.Context, weather *models.Weather) (*models.Weather, error) {
	const op = "postgresweather.CreateWeather"

	result := r.conn.WithContext(ctx).Create(weather)
	if result.Error != nil {
		return nil, richerror.New(op).
			WithError(result.Error).
			WithMessage(errormsg.ErrorMsgCantInsert).
			WithKind(richerror.KindUnexpected)
	}

	return weather, nil
}

func (r *DB) UpdateWeather(ctx context.Context, id uuid.UUID, updates map[string]any) (*models.Weather, error) {
	const op = "postgresweather.UpdateWeather"

	var weather models.Weather

	result := r.conn.WithContext(ctx).First(&weather, "id = ?", id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, richerror.New(op).
				WithError(result.Error).
				WithMessage(errormsg.ErrorMsgNotFound).
				WithKind(richerror.KindNotFound)
		}

		return nil, richerror.New(op).
			WithError(result.Error).
			WithMessage(errormsg.ErrorMsgCantScanQueryResult).
			WithKind(richerror.KindUnexpected)
	}

	updateResult := r.conn.WithContext(ctx).
		Model(&weather).
		Updates(updates)

	if updateResult.Error != nil {
		return nil, richerror.New(op).
			WithError(updateResult.Error).
			WithMessage(errormsg.ErrorMsgCantUpdate).
			WithKind(richerror.KindUnexpected).
			WithMeta(map[string]any{"id": id, "updates": updates})
	}

	return &weather, nil
}

func (r *DB) DeleteWeather(ctx context.Context, id uuid.UUID) error {
	const op = "postgresweather.DeleteWeather"

	result := r.conn.WithContext(ctx).Delete(&models.Weather{}, "id = ?", id)
	if result.Error != nil {
		return richerror.New(op).
			WithError(result.Error).
			WithMessage(errormsg.ErrorMsgCantDelete).
			WithKind(richerror.KindUnexpected).
			WithMeta(map[string]any{"id": id})
	}

	if result.RowsAffected == 0 {
		return richerror.New(op).
			WithMessage(errormsg.ErrorMsgNotFound).
			WithKind(richerror.KindNotFound).
			WithMeta(map[string]any{"id": id})
	}

	return nil
}

func (r *DB) GetLatestWeatherByCity(ctx context.Context, city string) (*models.Weather, error) {
	const op = "postgresweather.GetLatestWeatherByCity"
	var weather models.Weather

	result := r.conn.WithContext(ctx).
		Where("city ILIKE ?", city). // Case-insensitive match
		Order("fetched_at DESC").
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
