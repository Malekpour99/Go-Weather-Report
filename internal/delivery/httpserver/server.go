package httpserver

import (
	"fmt"
	"net/http"

	"github.com/Malekpour99/Go-Weather-Report/internal/config"
	"github.com/Malekpour99/Go-Weather-Report/internal/delivery/httpserver/weatherhandler"
	"github.com/Malekpour99/Go-Weather-Report/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type Server struct {
	config         config.Config
	weatherHandler weatherhandler.Handler
	Router         *echo.Echo
}

func New(config config.Config, weatherHandler weatherhandler.Handler) Server {
	return Server{
		config:         config,
		weatherHandler: weatherHandler,
		Router:         echo.New(),
	}
}

func (s Server) Serve() {
	// Echo instance
	router := s.Router

	// Middleware
	router.Use(middleware.RequestID())

	// router.Use(middleware.Logger())
	router.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogRequestID:     true,
		LogHost:          true,
		LogContentLength: true,
		LogProtocol:      true,
		LogMethod:        true,
		LogLatency:       true,
		LogError:         true,
		LogRemoteIP:      true,
		LogResponseSize:  true,
		LogURI:           true,
		LogStatus:        true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			errMsg := ""
			if v.Error != nil {
				errMsg = v.Error.Error()
			}

			logger.Logger.Named("http-server").Info("request",
				zap.String("request_id", v.RequestID),
				zap.String("host", v.Host),
				zap.String("content-length", v.ContentLength),
				zap.String("protocol", v.Protocol),
				zap.String("method", v.Method),
				zap.Duration("latency", v.Latency),
				zap.String("error", errMsg),
				zap.String("remote_ip", v.RemoteIP),
				zap.Int64("response_size", v.ResponseSize),
				zap.String("uri", v.URI),
				zap.Int("status", v.Status),
			)

			return nil
		},
	}))

	router.Use(middleware.Recover())

	// Routes
	router.GET("/health-check", s.healthCheck)

	s.weatherHandler.SetRoutes(router)

	// Starting Server
	address := fmt.Sprintf(":%d", s.config.HTTPServer.Port)

	err := router.Start(address)
	if err != nil && err != http.ErrServerClosed {
		fmt.Println("error starting server:", err)
	}
}
