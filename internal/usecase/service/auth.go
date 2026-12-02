package service

import (
	"context"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/usecase/auth/oauth"
	"smart-fridge-backend/pkg/crypto/argon2id"
)

type SessionCreator interface {
	Create(ctx context.Context, user *domain.User) (dto.Token, error)
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error)
	FindByIdentity(ctx context.Context, provider domain.Provider, uid string) (*domain.User, error)
}

type OauthTokensGenerator interface {
	Generate() dto.OAuthTokenPair
}

type AuthService struct {
	user UserRepository

	session SessionCreator

	providerRegistry *oauth.Registry
	oAuth            OauthTokensGenerator
	access           AccessTokenGenerator
}

func NewAuthService(
	auth UserRepository,
	session SessionCreator,
	access AccessTokenGenerator,
	providerRegistry *oauth.Registry,
	oAuth OauthTokensGenerator,
) *AuthService {
	return &AuthService{
		user:             auth,
		session:          session,
		access:           access,
		providerRegistry: providerRegistry,
		oAuth:            oAuth,
	}
}

func (s *AuthService) SignUp(ctx context.Context, input dto.Credentials) (dto.TokenPair, error) {
	hash, err := argon2id.Hash(input.Password, argon2id.DefaultParams)
	if err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign up: %w", err)
	}

	email, err := domain.NewEmail(input.Email)
	if err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign up: %w", err)
	}

	user := domain.NewUser(email)
	if err := user.SetPasswordHash(hash); err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign up: %w", err)
	}

	if err = s.user.Create(ctx, user); err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign up: %w", err)
	}

	return s.createSession(ctx, user)
}

func (s *AuthService) SignIn(ctx context.Context, input dto.Credentials) (dto.TokenPair, error) {
	email, err := domain.NewEmail(input.Email)
	if err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign in: %w", err)
	}

	user, err := s.user.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return dto.TokenPair{}, fmt.Errorf("sign in: %w", domain.ErrInvalidCredentials)
	} else if err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign in: %w", err)
	}

	if !user.HasPassword() {
		return dto.TokenPair{}, fmt.Errorf("sign in: %w", domain.ErrInvalidCredentials)
	}

	if err := argon2id.Compare(user.PasswordHash, input.Password); err != nil {
		return dto.TokenPair{}, fmt.Errorf("sign in: %w: %w", domain.ErrInvalidCredentials, err)
	}

	return s.createSession(ctx, user)
}

func (s *AuthService) OauthSignIn(providerName domain.Provider) (dto.OAuthOutput, error) {
	provider, err := s.providerRegistry.Get(providerName)
	if err != nil {
		return dto.OAuthOutput{}, fmt.Errorf("oauth sign in: %w", err)
	}

	tokens := s.oAuth.Generate()
	url := provider.AuthCodeURL(tokens.State, tokens.Verifier)
	return dto.OAuthOutput{
		State:    tokens.State,
		Verifier: tokens.Verifier,
		TTL:      tokens.TTL,
		URL:      url,
	}, nil
}

func (s *AuthService) OauthCallback(ctx context.Context, input dto.OAuthCallbackInput) (dto.Token, error) {
	provider, err := s.providerRegistry.Get(input.Provider)
	if err != nil {
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	info, err := provider.Exchange(ctx, input.Code, input.Verifier)
	if err != nil {
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	user, err := s.user.FindByIdentity(ctx, input.Provider, info.ProviderUserID)
	switch {
	case err == nil:
		return s.createOAuthSession(ctx, user)
	case !errors.Is(err, domain.ErrNotFound):
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	email, err := domain.NewEmail(info.Email)
	if err != nil {
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	user = domain.NewUser(email)
	_, err = s.user.FindByEmail(ctx, user.Email)
	switch {
	case err == nil:
		return dto.Token{}, fmt.Errorf("oauth callback: %w", domain.ErrAlreadyExists)
	case !errors.Is(err, domain.ErrNotFound):
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	if err := user.AddIdentity(input.Provider, info.ProviderUserID); err != nil {
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	if err := s.user.Create(ctx, user); err != nil {
		return dto.Token{}, fmt.Errorf("oauth callback: %w", err)
	}

	return s.createOAuthSession(ctx, user)
}

func (s *AuthService) createSession(ctx context.Context, user *domain.User) (dto.TokenPair, error) {
	refresh, err := s.session.Create(ctx, user)
	if err != nil {
		return dto.TokenPair{}, fmt.Errorf("create session: %w", err)
	}

	access, err := s.access.Generate(user)
	if err != nil {
		return dto.TokenPair{}, fmt.Errorf("create session: %w", err)
	}

	return dto.TokenPair{
		Refresh: refresh,
		Access:  access,
	}, nil
}

func (s *AuthService) createOAuthSession(ctx context.Context, user *domain.User) (dto.Token, error) {
	refresh, err := s.session.Create(ctx, user)
	if err != nil {
		return dto.Token{}, fmt.Errorf("create oauth session: %w", err)
	}

	return refresh, nil
}
