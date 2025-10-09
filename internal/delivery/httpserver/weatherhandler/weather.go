package weatherhandler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// GetAllWeather retrieves all weather records
func (h *Handler) GetAllWeather(c echo.Context) error {
	weathers, err := h.weatherSvc.ListAllWeathers(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, weathers)
}
