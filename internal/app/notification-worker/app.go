package notification_worker

import (
	"context"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/repository/postgres"
	"smart-fridge-backend/internal/repository/postgres/sqlc"
	"smart-fridge-backend/internal/transport/httpclient/webpush"
	"smart-fridge-backend/internal/usecase/scheduler"
	"smart-fridge-backend/internal/usecase/service"
	"smart-fridge-backend/internal/usecase/worker"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

func New(cfg *config.NotificationWorker) *fx.App {
	return fx.New(
		fx.Supply(cfg),
		fx.Supply(cfg.Push),
		fx.StopTimeout(cfg.ShutdownTimeout),

		notificationWorker,
	)
}

var notificationWorker = fx.Module("worker",
	fx.Provide(
		fx.Annotate(newPool, fx.As(fx.Self()), fx.As(new(sqlc.DBTX))),
		fx.Annotate(postgres.NewNotificationRepository, fx.As(fx.Self()), fx.As(new(service.NotificationRepository))),
		fx.Annotate(postgres.NewPushSubscriptionRepository, fx.As(new(service.PushSubscriptionRepository))),
		fx.Annotate(webpush.New, fx.As(new(service.PushSender))),
		service.NewNotificationService,
		scheduler.New,
		newWorker,
	),
	fx.Invoke(postgres.RegisterLifecycle),
	fx.Invoke(worker.RegisterNotificationLifecycle),
)

func newPool(cfg *config.NotificationWorker) (*pgxpool.Pool, error) {
	return postgres.NewPool(context.Background(), cfg.PSQL.DSN)
}

func newWorker(
	repo *postgres.NotificationRepository,
	sender *service.NotificationService,
	schedule *scheduler.Scheduler,
	cfg config.Push,
) *worker.NotificationWorker {
	return worker.New(repo, sender, schedule, cfg.PollInterval)
}
