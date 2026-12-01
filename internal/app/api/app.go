package api

import (
	"context"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/repository/postgres"
	"smart-fridge-backend/internal/repository/postgres/sqlc"
	"smart-fridge-backend/internal/repository/s3"
	"smart-fridge-backend/internal/transport/grpcclient"
	"smart-fridge-backend/internal/transport/http/api"
	"smart-fridge-backend/internal/transport/http/controllers"
	"smart-fridge-backend/internal/transport/http/utils/cookie"
	"smart-fridge-backend/internal/usecase/auth/oauth"
	"smart-fridge-backend/internal/usecase/auth/tokens"
	"smart-fridge-backend/internal/usecase/service"

	httpserver "smart-fridge-backend/internal/transport/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

func New(cfg *config.API) *fx.App {
	return fx.New(
		fx.Supply(cfg),
		fx.StopTimeout(cfg.ShutdownTimeout),

		infrastructure,
		usecases,
		transport,
	)
}

var infrastructure = fx.Module("infrastructure",
	fx.Provide(
		newImageStorage,
		newRecognitionClient,
		fx.Annotate(postgres.NewProductRepository, fx.As(new(service.ProductRepository))),
		fx.Annotate(postgres.NewCategoryRepository, fx.As(new(controllers.CategoryRepository))),
		fx.Annotate(postgres.NewSettingsRepository, fx.As(new(service.SettingsRepository))),
		fx.Annotate(newPool,
			fx.As(fx.Self()),
			fx.As(new(sqlc.DBTX)),
		),

		fx.Annotate(postgres.NewUserRepository,
			fx.As(new(service.UserRepository)),
			fx.As(new(service.UserFinder)),
		),
		fx.Annotate(postgres.NewSessionRepository,
			fx.As(new(service.SessionRepository)),
		),
		fx.Annotate(postgres.NewPushSubscriptionRepository, fx.As(new(controllers.PushSubscriptionRepository))),
	),
	fx.Invoke(postgres.RegisterLifecycle),
)

var usecases = fx.Module("usecases",
	fx.Provide(
		fx.Annotate(newAccessTokenManager,
			fx.As(new(service.AccessTokenGenerator)),
			fx.As(new(httpserver.AccessTokenVerifier)),
		),
		fx.Annotate(newRefreshTokenManager, fx.As(new(service.RefreshTokenGenerator))),
		fx.Annotate(service.NewSessionService,
			fx.As(fx.Self()),
			fx.As(new(service.SessionCreator)),
		),
		newOAuthProviders,
		fx.Annotate(newOAuthTokensManager, fx.As(new(service.OauthTokensGenerator))),
		service.NewAuthService,
		newProductService,
		newProductImageService,
		service.NewSettingsService,
	),
)

var transport = fx.Module("transport",
	fx.Provide(
		fx.Annotate(httpserver.NewAuthenticator, fx.As(new(httpserver.OpenApiAuthenticator))),
		newCookieFactory,
		controllers.NewAuthController,
		controllers.NewProductController,
		controllers.NewImageController,
		controllers.NewCategoryController,
		controllers.NewSettingController,
		controllers.NewPushController,
		fx.Annotate(httpserver.NewHandler, fx.As(new(api.StrictServerInterface))),
		httpserver.NewServer,
	),
	fx.Invoke(httpserver.RegisterLifecycle),
)

func newProductService(repo service.ProductRepository, imageStorage service.ImageStorage) *service.ProductService {
	return service.NewProductService(repo, imageStorage)
}

func newProductImageService(imageStorage service.ImageStorage, recognizer service.ProductRecognizer) *service.ProductImageService {
	return service.NewProductImageService(imageStorage, recognizer)
}

func newRecognitionClient(lifecycle fx.Lifecycle, cfg *config.API) (service.ProductRecognizer, error) {
	client, err := grpcclient.NewRecognitionClient(cfg.ML)
	if err != nil {
		return nil, err
	}

	lifecycle.Append(fx.StopHook(client.Close))
	return client, nil
}

func newPool(cfg *config.API) (*pgxpool.Pool, error) {
	return postgres.NewPool(context.Background(), cfg.PSQL.DSN)
}

func newImageStorage(cfg *config.API) (service.ImageStorage, error) {
	return s3.New(context.Background(), cfg.S3Storage)
}

func newAccessTokenManager(cfg *config.API) (*tokens.JWTTokenManager, error) {
	return tokens.NewTokenManager(cfg.Auth.JWTSecret, cfg.Auth.AccessTTL)
}

func newRefreshTokenManager(cfg *config.API) (*tokens.RefreshTokenManager, error) {
	return tokens.NewRefreshTokenManager(cfg.Auth.RefreshTTL)
}

func newOAuthProviders(cfg *config.API) *oauth.Registry {
	return oauth.NewRegistry(cfg.Oauth)
}

func newOAuthTokensManager(cfg *config.API) (*tokens.OauthTokensManger, error) {
	return tokens.NewOauthTokensManger(cfg.Oauth.TokensTTL)
}

func newCookieFactory(cfg *config.API) *cookie.Factory {
	return cookie.NewFactory(cfg.Env == config.EnvProd)
}
