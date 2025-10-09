package weatherhandler

import (
	"github.com/Malekpour99/Go-Weather-Report/internal/service/weatherservice"
)

type Handler struct {
	weatherSvc weatherservice.Service
}

func New(
	weatherSvc weatherservice.Service,
) Handler {
	return Handler{
		weatherSvc: weatherSvc,
	}
}
