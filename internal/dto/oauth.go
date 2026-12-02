package dto

import (
	"smart-fridge-backend/internal/domain"
	"time"
)

type OAuthOutput struct {
	State    string
	Verifier string
	TTL      time.Duration
	URL      string
}

type OAuthCallbackInput struct {
	Provider domain.Provider
	Code     string
	Verifier string
}

type OAuthIdentity struct {
	ProviderUserID string
	Email          string
}
