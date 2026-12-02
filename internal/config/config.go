package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
)

type API struct {
	HTTP      HTTP
	PSQL      PostgreSQL
	Auth      JWTBearer
	Oauth     OAuth
	S3Storage S3Storage
	ML        ML

	PushPublicKey   string        `env:"PUSH_PUBLIC_KEY"`
	Env             Env           `env:"APP_ENV" validate:"required,env"`
	ShutdownTimeout time.Duration `env:"API_SHUTDOWN_TIMEOUT" validate:"required,gt=0"`
}

type ML struct {
	Address  string        `env:"ML_ADDRESS"`
	Timeout  time.Duration `env:"ML_TIMEOUT" envDefault:"10s" validate:"gt=0"`
	Insecure bool          `env:"ML_INSECURE" envDefault:"false"`
}

type NotificationWorker struct {
	PSQL PostgreSQL
	Push Push

	ShutdownTimeout time.Duration `env:"NW_SHUTDOWN_TIMEOUT" validate:"required,gt=0"`
}

func Load[Config API | NotificationWorker]() (Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("can't parse config: %w", err)
	}

	validate := validator.New()

	if err := registerEnvValidation(validate); err != nil {
		return cfg, fmt.Errorf("can't register env validation: %w", err)
	}

	if err := validate.Struct(&cfg); err != nil {
		return cfg, fmt.Errorf("config validation error: %w", err)
	}

	return cfg, nil
}

func registerEnvValidation(validate *validator.Validate) error {
	return validate.RegisterValidation("env", func(fl validator.FieldLevel) bool {
		if v, ok := fl.Field().Interface().(Env); ok {
			return v.IsValid()
		}
		return false
	})
}
