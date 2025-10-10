package weatherservice

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
	"github.com/Malekpour99/Go-Weather-Report/pkg/openweather"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	"github.com/google/uuid"
)

type Repository interface {
	GetAllWeathers(ctx context.Context) ([]models.Weather, error)
	GetWeatherByID(ctx context.Context, id uuid.UUID) (*models.Weather, error)
	CreateWeather(ctx context.Context, weather *models.Weather) (*models.Weather, error)
	UpdateWeather(ctx context.Context, id uuid.UUID, updates map[string]any) (*models.Weather, error)
}

type Config struct {
	APIKey string `koanf:"api_key"`
}

type Service struct {
	config     Config
	repository Repository
}

func New(config Config, repository Repository) Service {
	return Service{
		config:     config,
		repository: repository,
	}
}

func (s Service) GetAllWeathers(ctx context.Context) ([]schemata.WeatherResponse, error) {
	const op = "weatherservice.GetAllWeathers"

	weathers, err := s.repository.GetAllWeathers(ctx)
	if err != nil {
		return nil, richerror.New(op).WithError(err)
	}

	responses := make([]schemata.WeatherResponse, len(weathers))
	for i, weather := range weathers {
		responses[i] = weather.ToResponse()
	}

	return responses, nil
}

func (s *Service) GetWeatherByID(ctx context.Context, id uuid.UUID) (*schemata.WeatherResponse, error) {
	const op = "weatherservice.GetWeatherByID"

	weather, err := s.repository.GetWeatherByID(ctx, id)
	if err != nil {
		return nil, richerror.New(op).
			WithError(err).
			WithMeta(map[string]any{"id": id})
	}

	response := weather.ToResponse()
	return &response, nil
}

func (s *Service) CreateWeather(ctx context.Context, createReq schemata.CreateWeatherRequest) (*schemata.WeatherResponse, error) {
	const op = "weatherservice.CreateWeather"

	resp, err := openweather.GetWeather(ctx, createReq.CityName, createReq.Country, s.config.APIKey)
	if err != nil {
		return nil, richerror.New(op).
			WithError(err).
			WithMessage("failed to get weather from open weather").
			WithMeta(map[string]any{
				"city_name": createReq.CityName,
				"country":   createReq.Country,
			})
	}
	defer resp.Body.Close()

	var weather_data schemata.OpenWeatherResponse
	if decodeErr := json.NewDecoder(resp.Body).Decode(&weather_data); decodeErr != nil {
		return nil, richerror.New(op).
			WithError(decodeErr).
			WithMessage("failed to decode open weather response").
			WithKind(richerror.KindUnexpected).
			WithMeta(map[string]any{"body": resp.Body})
	}

	weather := &models.Weather{
		City:        weather_data.Name,
		Country:     weather_data.Sys.Country,
		Temperature: weather_data.Main.Temp,
		Humidity:    weather_data.Main.Humidity,
		WindSpeed:   weather_data.Wind.Speed,
		FetchedAt:   time.Unix(weather_data.Dt, 0),
	}

	if len(weather_data.Weather) > 0 {
		weather.Description = weather_data.Weather[0].Description
	}

	upsertedWeather, dbErr := s.repository.CreateWeather(ctx, weather)
	if dbErr != nil {
		return nil, richerror.New(op).
			WithError(dbErr).
			WithMeta(map[string]any{"weather": *weather})
	}

	response := upsertedWeather.ToResponse()
	return &response, nil
}

func (s *Service) UpdateWeather(ctx context.Context, id uuid.UUID, updateReq schemata.UpdateWeatherRequest) (*schemata.WeatherResponse, error) {
	const op = "weatherservice.UpdateWeather"

	updatesMap := make(map[string]any)
	val := reflect.ValueOf(updateReq)
	typ := reflect.TypeOf(updateReq)

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		jsonTag := fieldType.Tag.Get("json")

		// Only consider exported fields with a JSON tag
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// Dereference pointer fields and check for nil
		if field.Kind() == reflect.Ptr && !field.IsNil() {
			updatesMap[jsonTag] = field.Elem().Interface()
		}
	}

	updatedWeather, err := s.repository.UpdateWeather(ctx, id, updatesMap)
	if err != nil {
		return nil, richerror.New(op).
			WithError(err).
			WithMeta(map[string]any{
				"id":      id,
				"updates": updateReq,
			})
	}

	response := updatedWeather.ToResponse()
	return &response, nil
}
