package weatherservice

import (
	"context"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	"github.com/google/uuid"
)

type Repository interface {
	GetAllWeathers(ctx context.Context) ([]models.Weather, error)
	GetWeatherByID(ctx context.Context, id uuid.UUID) (*models.Weather, error)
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
