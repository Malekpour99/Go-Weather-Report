package config

import (
	"time"

	"github.com/Malekpour99/Go-Weather-Report/internal/adapter/postgres"
	"github.com/Malekpour99/Go-Weather-Report/internal/service/weatherservice"
)

type Application struct {
	GracefulShutdownTimeout time.Duration `koanf:"graceful_shutdown_timeout"`
}

type HTTPServer struct {
	Port int `koanf:"port"`
}

type Config struct {
	Application Application           `koanf:"application"`
	HTTPServer  HTTPServer            `koanf:"http_server"`
	Postgres    postgres.Config       `koanf:"postgres"`
	Weather     weatherservice.Config `koanf:"weather"`
}
