package controllers

import (
	"context"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/transport/http/api"
	"smart-fridge-backend/internal/transport/http/utils/cookie"
	"smart-fridge-backend/internal/usecase/service"

	"github.com/labstack/echo/v5"
)

type AuthController struct {
	cookies *cookie.Factory

	auth    *service.AuthService
	session *service.SessionService
	push    PushSubscriptionRepository

	frontendURL string
}

func NewAuthController(
	cookies *cookie.Factory,
	auth *service.AuthService,
	session *service.SessionService,
	cfg *config.API,
	push PushSubscriptionRepository,
) *AuthController {
	return &AuthController{
		cookies:     cookies,
		push:        push,
		auth:        auth,
		session:     session,
		frontendURL: cfg.HTTP.FrontendURL,
	}
}

// SignUp processes a user registration request via email and password.
func (c *AuthController) SignUp(ctx context.Context, req api.SignUpRequestObject) (api.SignUpResponseObject, error) {
	resp, err := c.authenticate(ctx, req.Body, c.auth.SignUp)
	if err != nil {
		return nil, err
	}

	return api.SignUp201JSONResponse{AuthSuccessJSONResponse: resp}, nil
}

// SignIn handles the user login request using an email and password.
func (c *AuthController) SignIn(ctx context.Context, req api.SignInRequestObject) (api.SignInResponseObject, error) {
	resp, err := c.authenticate(ctx, req.Body, c.auth.SignIn)
	if err != nil {
		return nil, err
	}

	return api.SignIn200JSONResponse{AuthSuccessJSONResponse: resp}, nil
}

// Refresh handles the request to update the session and its associated tokens.
func (c *AuthController) Refresh(ctx context.Context, request api.RefreshRequestObject) (api.RefreshResponseObject, error) {
	if request.Params.RefreshToken == nil || *request.Params.RefreshToken == "" {
		return nil, domain.ErrInvalidSession
	}
	oldRefresh := *request.Params.RefreshToken

	pair, err := c.session.Rotate(ctx, oldRefresh)
	if err != nil {
		return nil, err
	}

	return api.Refresh200JSONResponse{
		AuthSuccessJSONResponse: c.newAuthSuccessResponse(pair),
	}, nil
}

// Logout handles the request to log out of the system.
func (c *AuthController) Logout(ctx context.Context, request api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	refresh := request.Params.RefreshToken
	if request.Params.PushBinding != nil {
		if err := c.push.RevokeBrowser(ctx, *request.Params.PushBinding); err != nil {
			return nil, err
		}
	}

	if err := c.session.Revoke(ctx, refresh); err != nil {
		return nil, err
	}

	return api.Logout204Response{
		Headers: api.Logout204ResponseHeaders{
			SetCookie: []string{
				c.cookies.ClearCookie(cookie.RefreshTokenCookieName, cookie.AuthPath).String(),
				c.cookies.ClearCookie(cookie.PushBindingCookieName, cookie.AuthPath).String(),
				c.cookies.ClearCookie(cookie.RefreshTokenCookieName, cookie.LegacyRefreshPath).String(),
			},
		},
	}, nil
}

// OauthSignIn handles an authorization request via a third-party provider and redirects to the corresponding authorization site.
func (c *AuthController) OauthSignIn(_ context.Context, request api.OauthSignInRequestObject) (api.OauthSignInResponseObject, error) {
	output, err := c.auth.OauthSignIn(domain.Provider(request.Provider))
	if err != nil {
		return nil, err
	}

	return api.OauthSignIn302Response{
		Headers: api.OauthSignIn302ResponseHeaders{
			Location: &output.URL,
			SetCookie: []string{
				c.cookies.CreateOAuthStateCookie(output.State, output.TTL).String(),
				c.cookies.CreateOAuthVerifierCookie(output.Verifier, output.TTL).String(),
			},
		},
	}, nil
}

// OauthCallback handles the request received from a third-party provider and then redirects the user to the appropriate page.
func (c *AuthController) OauthCallback(ctx context.Context, request api.OauthCallbackRequestObject) (api.OauthCallbackResponseObject, error) {
	p := request.Params

	if p.State != p.OauthState {
		return nil, echo.ErrBadRequest
	}

	if p.Error != nil {
		return c.redirectWithErrorOnCallback(c.frontendURL+"/login", *p.Error), nil
	}

	if p.Code == nil || *p.Code == "" {
		return nil, echo.ErrBadRequest
	}

	refresh, err := c.auth.OauthCallback(ctx, dto.OAuthCallbackInput{
		Provider: domain.Provider(request.Provider),
		Code:     *p.Code,
		Verifier: p.OauthVerifier,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrOAuthCodeInvalid):
			return c.redirectWithErrorOnCallback(c.frontendURL+"/login", "invalid_grant"), nil
		case errors.Is(err, domain.ErrAlreadyExists):
			return c.redirectWithErrorOnCallback(c.frontendURL+"/login", "already_exists"), nil
		case errors.Is(err, domain.ErrProviderUnavailable):
			return c.redirectWithErrorOnCallback(c.frontendURL+"/login", "provider_unavailable"), nil
		}

		return nil, err
	}

	return api.OauthCallback302Response{
		Headers: api.OauthCallback302ResponseHeaders{
			Location: new(c.frontendURL + "/fridge"),
			SetCookie: []string{
				c.cookies.ClearCookie(cookie.OAuthStateCookieName, cookie.AuthPath).String(),
				c.cookies.ClearCookie(cookie.OAuthVerifierCookieName, cookie.AuthPath).String(),
				c.cookies.CreateRefreshTokenCookie(refresh.Body, refresh.TTL).String(),
			},
		},
	}, nil
}

// authenticate is a helper method for user authentication.
func (c *AuthController) authenticate(
	ctx context.Context,
	body *api.Credentials,
	call func(context.Context, dto.Credentials) (dto.TokenPair, error),
) (api.AuthSuccessJSONResponse, error) {
	pair, err := call(ctx, dto.Credentials{
		Email:    string(body.Email),
		Password: body.Password,
	})
	if err != nil {
		return api.AuthSuccessJSONResponse{}, err
	}

	return c.newAuthSuccessResponse(pair), nil
}

// newAuthSuccessResponse is a helper method for constructing a response upon successful authentication.
func (c *AuthController) newAuthSuccessResponse(pair dto.TokenPair) api.AuthSuccessJSONResponse {
	return api.AuthSuccessJSONResponse{
		Body: api.TokenResponse{
			AccessToken: pair.Access.Body,
			ExpiresIn:   int(pair.Access.TTL.Seconds()),
			TokenType:   "Bearer",
		},
		Headers: api.AuthSuccessResponseHeaders{
			SetCookie: []string{
				c.cookies.CreateRefreshTokenCookie(pair.Refresh.Body, pair.Refresh.TTL).String(),
				c.cookies.ClearCookie(cookie.RefreshTokenCookieName, cookie.LegacyRefreshPath).String(),
			},
		},
	}
}

// redirectWithErrorOnCallback is a helper method for generating a redirect response that includes errors.
func (c *AuthController) redirectWithErrorOnCallback(location, errStr string) api.OauthCallback302Response {
	return api.OauthCallback302Response{
		Headers: api.OauthCallback302ResponseHeaders{
			Location: new(fmt.Sprintf("%s?error=%s", location, errStr)),
			SetCookie: []string{
				c.cookies.ClearCookie(cookie.OAuthStateCookieName, cookie.AuthPath).String(),
				c.cookies.ClearCookie(cookie.OAuthVerifierCookieName, cookie.AuthPath).String(),
			},
		},
	}
}
