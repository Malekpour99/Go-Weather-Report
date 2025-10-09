package weatherhandler

import (
	"github.com/Malekpour99/Go-Weather-Report/internal/service/weatherservice"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	weatherSvc weatherservice.Service
	validate   *validator.Validate
}

func New(
	weatherSvc weatherservice.Service,
) Handler {
	return Handler{
		weatherSvc: weatherSvc,
		validate:   validator.New(),
	}
}
