package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/yandex"
)

const (
	yandexUserInfoURL = "https://login.yandex.ru/info?format=json"
	maxErrorBodySize  = 512
)

type YandexProvider struct {
	cfg    *oauth2.Config
	client *http.Client
}

type yandexUserInfo struct {
	ID    string `json:"id"`
	Email string `json:"default_email"`
}

func NewYandexProvider(cfg config.YandexOAuth, client *http.Client) *YandexProvider {
	return &YandexProvider{
		cfg: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint:     yandex.Endpoint,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		},
		client: client,
	}
}

func (p *YandexProvider) AuthCodeURL(state, verifier string) string {
	return p.cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

func (p *YandexProvider) Exchange(ctx context.Context, code, verifier string) (dto.OAuthIdentity, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, p.client)

	token, err := p.cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		var responseError *oauth2.RetrieveError
		if errors.As(err, &responseError) && responseError.ErrorCode == "invalid_grant" {
			return dto.OAuthIdentity{}, domain.ErrOAuthCodeInvalid
		}
		return dto.OAuthIdentity{}, fmt.Errorf("exchange code: %w", domain.ErrProviderUnavailable)
	}

	info, err := p.fetchUserInfo(ctx, token.AccessToken)
	if err != nil {
		return dto.OAuthIdentity{}, err
	}

	return dto.OAuthIdentity{ProviderUserID: info.ID, Email: info.Email}, nil
}

func (p *YandexProvider) fetchUserInfo(ctx context.Context, accessToken string) (yandexUserInfo, error) {
	resp, err := p.doUserInfoRequest(ctx, accessToken)
	if err != nil {
		return yandexUserInfo{}, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return decodeUserInfo(resp)
}

func (p *YandexProvider) doUserInfoRequest(ctx context.Context, accessToken string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, yandexUserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "OAuth "+accessToken)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrProviderUnavailable, err)
	}

	return resp, nil
}

func decodeUserInfo(resp *http.Response) (yandexUserInfo, error) {
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodySize))
		return yandexUserInfo{}, fmt.Errorf("%w: status %d: %s", domain.ErrProviderUnavailable, resp.StatusCode, string(body))
	}

	var info yandexUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return yandexUserInfo{}, fmt.Errorf("%w: decode json: %w", domain.ErrProviderUnavailable, err)
	}

	return info, nil
}
