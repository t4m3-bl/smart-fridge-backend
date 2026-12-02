package config

import "time"

type Push struct {
	Subject        string        `env:"PUSH_SUBJECT" validate:"required"`
	PublicKey      string        `env:"PUSH_PUBLIC_KEY" validate:"required"`
	PrivateKey     string        `env:"PUSH_PRIVATE_KEY" validate:"required"`
	PollInterval   time.Duration `env:"PUSH_POLL_INTERVAL" envDefault:"30s" validate:"gt=0"`
	RequestTimeout time.Duration `env:"PUSH_REQUEST_TIMEOUT" envDefault:"10s" validate:"gt=0"`
}
