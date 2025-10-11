package weatherhandler

import (
	"net/http"
	"strings"

	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
	"github.com/Malekpour99/Go-Weather-Report/pkg/httpmsg"
	"github.com/Malekpour99/Go-Weather-Report/pkg/pagination"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// GetAllWeathers retrieves all weather records
func (h *Handler) GetAllWeathers(c echo.Context) error {

	paginationData := pagination.PreparePaginationData(c.QueryParam("page"), c.QueryParam("page_size"))
	req := schemata.AllWeathersRequest{
		Pagination: paginationData,
	}

	weathers, err := h.weatherSvc.GetAllWeathers(c.Request().Context(), req)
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

	weather, err := h.weatherSvc.GetWeatherByID(c.Request().Context(), id)
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, weather)
}

// CreateWeather fetches weather data from OpenWeatherMap and stores it
func (h *Handler) CreateWeather(c echo.Context) error {
	var req schemata.CreateWeatherRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":   "invalid_request",
			"message": err.Error(),
		})
	}

	if fieldErrors, err := h.weatherValidator.ValidateCreateWeatherRequest(req); err != nil {
		msg, code := httpmsg.Error(err)
		return c.JSON(code, echo.Map{
			"message": msg,
			"errors":  fieldErrors,
		})
	}

	weather, err := h.weatherSvc.CreateWeather(c.Request().Context(), req)
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusCreated, weather)
}

// UpdateWeather updates an existing weather record by its UUID
func (h *Handler) UpdateWeather(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid UUID format"})
	}

	var req schemata.UpdateWeatherRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":   "invalid_request",
			"message": err.Error(),
		})
	}

	if fieldErrors, err := h.weatherValidator.ValidateUpdateWeatherRequest(req); err != nil {
		msg, code := httpmsg.Error(err)
		return c.JSON(code, echo.Map{
			"message": msg,
			"errors":  fieldErrors,
		})
	}

	weather, err := h.weatherSvc.UpdateWeather(c.Request().Context(), id, req)
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, weather)
}

// DeleteWeather deletes a weather record by its UUID
func (h *Handler) DeleteWeather(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid UUID format"})
	}

	svcErr := h.weatherSvc.DeleteWeather(c.Request().Context(), id)
	if svcErr != nil {
		msg, code := httpmsg.Error(svcErr)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusNoContent, nil)
}

// GetLatestWeatherByCity retrieves the latest weather record for a specified city
func (h *Handler) GetLatestWeatherByCity(c echo.Context) error {
	city := c.Param("city")

	req := schemata.LatestWeatherRequest{
		City: strings.ToLower(city),
	}

	if fieldErrors, err := h.weatherValidator.ValidateLatestWeatherRequest(req); err != nil {
		msg, code := httpmsg.Error(err)
		return c.JSON(code, echo.Map{
			"message": msg,
			"errors":  fieldErrors,
		})
	}

	weather, err := h.weatherSvc.GetLatestWeatherByCity(c.Request().Context(), req)
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, weather)
}
