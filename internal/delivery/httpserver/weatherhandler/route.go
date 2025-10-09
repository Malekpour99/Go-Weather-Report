package weatherhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(httpServer *echo.Echo) {
	weatherGroup := httpServer.Group("/weathers")

	weatherGroup.GET("", h.GetAllWeather)
}
