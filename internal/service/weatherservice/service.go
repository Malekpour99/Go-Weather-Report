package weatherservice

import (
	"context"

	"github.com/Malekpour99/Go-Weather-Report/internal/models"
	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
)

type Repository interface {
	GetAllWeathers(ctx context.Context) ([]models.Weather, error)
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

func (s Service) ListAllWeathers(ctx context.Context) ([]schemata.WeatherResponse, error) {
	weathers, err := s.repository.GetAllWeathers(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]schemata.WeatherResponse, len(weathers))
	for i, weather := range weathers {
		responses[i] = weather.ToResponse()
	}

	return responses, nil
}
