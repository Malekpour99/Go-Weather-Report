package weatherhandler

import (
	"github.com/Malekpour99/Go-Weather-Report/internal/service/weatherservice"
	"github.com/Malekpour99/Go-Weather-Report/internal/validator/weathervalidator"
)

type Handler struct {
	weatherSvc       weatherservice.Service
	weatherValidator weathervalidator.Validator
}

func New(
	weatherSvc weatherservice.Service,
	weatherValidator weathervalidator.Validator,
) Handler {
	return Handler{
		weatherSvc:       weatherSvc,
		weatherValidator: weatherValidator,
	}
}
