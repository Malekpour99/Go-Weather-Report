package weatherhandler

import (
	"net/http"

	"github.com/Malekpour99/Go-Weather-Report/pkg/httpmsg"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// GetAllWeathers retrieves all weather records
func (h *Handler) GetAllWeathers(c echo.Context) error {
	weathers, err := h.weatherSvc.GetAllWeathers(c.Request().Context())
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, weathers)
}

// GetWeatherByID retrieves a weather record by its UUID
func (h *Handler) GetWeatherByID(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid UUID format"})
	}

	weathers, err := h.weatherSvc.GetWeatherByID(c.Request().Context(), id)
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, weathers)
}
