package controllers

import (
	"context"
	"crypto/rand"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/transport/http/api"
	"smart-fridge-backend/internal/transport/http/middleware"
	"smart-fridge-backend/internal/transport/http/utils/cookie"
	"smart-fridge-backend/pkg/crypto/sha256"
	"time"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
)

const pushBindingTTL = 365 * 24 * time.Hour

type PushController struct {
	push      PushSubscriptionRepository
	cookies   *cookie.Factory
	publicKey string
}

type PushSubscriptionRepository interface {
	Upsert(context.Context, domain.UserID, dto.PushSubscriptionInput) (uuid.UUID, error)
	Revoke(context.Context, domain.UserID, domain.PushSubscriptionID) error
	RevokeBrowser(context.Context, string) error
}

func NewPushController(push PushSubscriptionRepository, cookies *cookie.Factory, cfg *config.API) *PushController {
	return &PushController{
		push:      push,
		cookies:   cookies,
		publicKey: cfg.PushPublicKey,
	}
}

func (c *PushController) GetVapidPublicKey(_ context.Context, _ api.GetVapidPublicKeyRequestObject) (api.GetVapidPublicKeyResponseObject, error) {
	if c.publicKey == "" {
		return nil, domain.ErrPushNotConfigured
	}

	return api.GetVapidPublicKey200JSONResponse{
		VapidPublicKeySuccessJSONResponse: api.VapidPublicKeySuccessJSONResponse{PublicKey: c.publicKey},
	}, nil
}

func (c *PushController) UpsertPushSubscription(ctx context.Context, request api.UpsertPushSubscriptionRequestObject) (api.UpsertPushSubscriptionResponseObject, error) {
	if c.publicKey == "" {
		return nil, domain.ErrPushNotConfigured
	}

	userID, err := middleware.GetUserID(ctx)
	if err != nil {
		return nil, err
	}

	token := rand.Text()
	id, err := c.push.Upsert(ctx,
		domain.UserID(userID),
		dto.PushSubscriptionInput{
			Endpoint:        request.Body.Endpoint,
			P256DH:          request.Body.Keys.P256dh,
			Auth:            request.Body.Keys.Auth,
			LogoutTokenHash: new(sha256.Hash(token)),
		},
	)
	if err != nil {
		return nil, err
	}

	return api.UpsertPushSubscription200JSONResponse{
		Body: api.PushSubscriptionRegistered{Id: openapitypes.UUID(id)},
		Headers: api.UpsertPushSubscription200ResponseHeaders{
			SetCookie: []string{
				c.cookies.CreatePushBindingCookie(token, pushBindingTTL).String(),
			},
		},
	}, nil
}

func (c *PushController) DeletePushSubscription(ctx context.Context, request api.DeletePushSubscriptionRequestObject) (api.DeletePushSubscriptionResponseObject, error) {
	userID, err := middleware.GetUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err = c.push.Revoke(ctx, domain.UserID(userID), domain.PushSubscriptionID(request.SubscriptionId)); err != nil {
		return nil, err
	}

	return api.DeletePushSubscription204Response{}, nil
}
