package config

import "time"

type HTTP struct {
	Addr            string        `env:"HTTP_ADDR" validate:"required"`
	FrontendURL     string        `env:"HTTP_FRONTEND_URL" validate:"required,url"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s" validate:"required,gt=0"`
	CORSOrigins     []string      `env:"HTTP_CORS_ORIGINS" envSeparator:"," validate:"required"`
	SwaggerEnabled  bool          `env:"HTTP_SWAGGER_ENABLED" envDefault:"false"`
}
