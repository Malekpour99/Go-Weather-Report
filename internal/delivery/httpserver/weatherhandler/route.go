package weatherhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(httpServer *echo.Echo) {
	weatherGroup := httpServer.Group("/weathers")

	weatherGroup.GET("", h.GetAllWeathers)
	weatherGroup.GET("/latest/:city", h.GetLatestWeatherByCity)
	weatherGroup.GET("/:id", h.GetWeatherByID)
	weatherGroup.POST("", h.CreateWeather)
	weatherGroup.PUT("/:id", h.UpdateWeather)
	weatherGroup.DELETE("/:id", h.DeleteWeather)
}
