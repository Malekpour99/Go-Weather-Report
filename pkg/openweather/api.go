package openweather

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Malekpour99/Go-Weather-Report/logger"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	"go.uber.org/zap"
)

// GetWeather fetches weather data from OpenWeatherMap API for a given city and country.
func GetWeather(ctx context.Context, cityName, country, apiKey string) (*http.Response, error) {
	const op = "openweather.GetWeather"

	url := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?q=%s,%s&appid=%s&units=metric",
		cityName, country, apiKey,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		logger.Logger.Named("openweather").Error(err.Error())
		return nil, richerror.New(op).
			WithError(err).
			WithMessage("failed to create open weather request").
			WithKind(richerror.KindInvalid)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.Logger.Named("openweather").Error(err.Error())
		return nil, richerror.New(op).
			WithError(err).
			WithMessage("failed to fetch weather data").
			WithKind(richerror.KindInvalid)
	}

	if resp.StatusCode != http.StatusOK {
		logger.Logger.Named("openweather").Error("open weather request status was not ok", zap.Any("status", resp.Status))
		return nil, richerror.New(op).
			WithError(err).
			WithMessage("open weather request stats was not ok!").
			WithKind(richerror.KindUnexpected)
	}

	return resp, nil
}
