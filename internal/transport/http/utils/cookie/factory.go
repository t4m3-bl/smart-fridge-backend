package cookie

import (
	"math"
	"net/http"
	"time"
)

type Name string

const (
	PushBindingCookieName   Name = "push_binding"
	RefreshTokenCookieName  Name = "refresh_token"
	OAuthStateCookieName    Name = "oauth_state"
	OAuthVerifierCookieName Name = "oauth_verifier"
)

type Path string

const (
	AuthPath          Path = "/api/v1/auth/"
	LegacyRefreshPath Path = "/api/v1/auth/refresh"
)

type Factory struct {
	secure bool
}

func NewFactory(secure bool) *Factory {
	return &Factory{secure: secure}
}

func (f *Factory) newCookie(name Name, value string, ttl time.Duration, sameSite http.SameSite) *http.Cookie {
	// #nosec G124
	return &http.Cookie{
		Name:     string(name),
		Value:    value,
		Path:     string(AuthPath),
		MaxAge:   int(math.Ceil(ttl.Seconds())),
		HttpOnly: true,
		Secure:   f.secure,
		SameSite: sameSite,
	}
}

func (f *Factory) CreateRefreshTokenCookie(value string, ttl time.Duration) *http.Cookie {
	return f.newCookie(RefreshTokenCookieName, value, ttl, http.SameSiteLaxMode)
}

func (f *Factory) CreateOAuthStateCookie(value string, ttl time.Duration) *http.Cookie {
	return f.newCookie(OAuthStateCookieName, value, ttl, http.SameSiteLaxMode)
}

func (f *Factory) CreateOAuthVerifierCookie(value string, ttl time.Duration) *http.Cookie {
	return f.newCookie(OAuthVerifierCookieName, value, ttl, http.SameSiteLaxMode)
}

func (f *Factory) CreatePushBindingCookie(value string, ttl time.Duration) *http.Cookie {
	return f.newCookie(PushBindingCookieName, value, ttl, http.SameSiteStrictMode)
}

func (f *Factory) ClearCookie(name Name, path Path) *http.Cookie {
	// #nosec G124
	return &http.Cookie{
		Name:     string(name),
		Value:    "",
		Path:     string(path),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   f.secure,
		SameSite: http.SameSiteLaxMode,
	}
}
