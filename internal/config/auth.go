package config

import (
	"time"
)

type Auth struct {
	JWTBearer JWTBearer
	OAuth     OAuth
}

type JWTBearer struct {
	JWTSecret  string        `env:"AUTH_JWT_SECRET" validate:"required,min=32"`
	AccessTTL  time.Duration `env:"AUTH_JWT_ACCESS_TTL" envDefault:"15m" validate:"required,gt=0"`
	RefreshTTL time.Duration `env:"AUTH_JWT_REFRESH_TTL" envDefault:"720h" validate:"required,gt=0"`
}

type OAuth struct {
	ClientTimeout time.Duration `env:"OAUTH_CLIENT_TIMEOUT" envDefault:"10s" validate:"required,gt=0"`
	TokensTTL     time.Duration `env:"OAUTH_TOKENS_TTL" envDefault:"10m" validate:"required,gt=0"`
	Yandex        YandexOAuth
}

type YandexOAuth struct {
	ClientID     string   `env:"OAUTH_YANDEX_CLIENT_ID" validate:"required"`
	ClientSecret string   `env:"OAUTH_YANDEX_CLIENT_SECRET" validate:"required"`
	RedirectURL  string   `env:"OAUTH_YANDEX_REDIRECT_URL" validate:"required,url"`
	Scopes       []string `env:"OAUTH_YANDEX_SCOPES" envDefault:"login:email" envSeparator:"," validate:"required,gt=0"`
}
