package config

type PostgreSQL struct {
	DSN string `env:"DATABASE_URL" validate:"required"`
}
