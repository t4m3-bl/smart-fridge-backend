package domain

import (
	"uuid"
)

type IdentityID uuid.UUID

type Identity struct {
	Provider       Provider
	ProviderUserID string
}

func NewIdentity(provider Provider, providerUserID string) (*Identity, error) {
	if !provider.IsValid() {
		return nil, NewValidationErr("provider", "unknown provider")
	}

	if providerUserID == "" {
		return nil, NewValidationErr("providerUserId", "provider must have uid")
	}

	return &Identity{
		Provider:       provider,
		ProviderUserID: providerUserID,
	}, nil
}
