package oauth

import (
	"context"
	"errors"
	"net/http"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
)

var ErrUnknownProvider = errors.New("unknown provider")

type Provider interface {
	AuthCodeURL(state, verifier string) string
	Exchange(ctx context.Context, code, verifier string) (dto.OAuthIdentity, error)
}

type Registry struct {
	providers map[domain.Provider]Provider
}

func NewRegistry(cfg config.OAuth) *Registry {
	client := &http.Client{Timeout: cfg.ClientTimeout}

	return &Registry{
		providers: map[domain.Provider]Provider{
			domain.ProviderYandex: NewYandexProvider(cfg.Yandex, client),
		},
	}
}

func (r *Registry) Get(name domain.Provider) (Provider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, ErrUnknownProvider
	}

	return p, nil
}
