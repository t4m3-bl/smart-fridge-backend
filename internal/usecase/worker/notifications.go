package worker

import (
	"context"
	"fmt"
	"log/slog"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/usecase/scheduler"
	"time"

	"go.uber.org/fx"
	"golang.org/x/sync/errgroup"
)

type ScheduleLister interface {
	ListSchedules(context.Context) ([]domain.NotificationSchedule, error)
}

type DailySender interface {
	SendDaily(context.Context, domain.NotificationSchedule) error
}

const (
	maxConcurrentSends = 16
	maxIdleWait        = time.Hour
)

type NotificationWorker struct {
	schedules    ScheduleLister
	sender       DailySender
	pollInterval time.Duration

	scheduler *scheduler.Scheduler
	cancel    context.CancelFunc
	done      chan struct{}
}

func New(schedules ScheduleLister, sender DailySender, schedule *scheduler.Scheduler, pollInterval time.Duration) *NotificationWorker {
	return &NotificationWorker{
		schedules:    schedules,
		sender:       sender,
		pollInterval: pollInterval,
		scheduler:    schedule,
	}
}

func RegisterNotificationLifecycle(lc fx.Lifecycle, w *NotificationWorker) {
	lc.Append(fx.Hook{
		OnStart: w.Start,
		OnStop:  w.Stop,
	})
}

func (w *NotificationWorker) Start(startCtx context.Context) error {
	if err := w.refresh(startCtx); err != nil {
		return fmt.Errorf("initial schedule refresh: %w", err)
	}

	ctx, cancel := context.WithCancel(context.WithoutCancel(startCtx))
	w.cancel = cancel
	w.done = make(chan struct{})

	go w.run(ctx)

	return nil
}

func (w *NotificationWorker) Stop(ctx context.Context) error {
	if w.cancel == nil {
		return nil
	}

	w.cancel()

	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *NotificationWorker) run(ctx context.Context) {
	defer close(w.done)

	poll := time.NewTicker(w.pollInterval)
	defer poll.Stop()

	timer := time.NewTimer(w.scheduler.NextWait(time.Now(), maxIdleWait))
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
			if err := w.refresh(ctx); err != nil && ctx.Err() == nil {
				slog.Error("refresh push schedules failed", "error", err)
			}
		case <-timer.C:
			w.runDue(ctx, time.Now())
		}

		timer.Reset(w.scheduler.NextWait(time.Now(), maxIdleWait))
	}
}

func (w *NotificationWorker) refresh(ctx context.Context) error {
	schedules, err := w.schedules.ListSchedules(ctx)
	if err != nil {
		return fmt.Errorf("list schedules: %w", err)
	}

	if err := w.scheduler.Sync(schedules, time.Now()); err != nil {
		slog.Error("some push schedules are invalid", "error", err)
	}

	return nil
}

func (w *NotificationWorker) runDue(ctx context.Context, now time.Time) {
	var group errgroup.Group
	group.SetLimit(maxConcurrentSends)

	for _, settings := range w.scheduler.PopDue(now) {
		group.Go(func() error {
			if err := w.sender.SendDaily(ctx, settings); err != nil && ctx.Err() == nil {
				slog.Error("daily push failed", "user_id", settings.UserID, "error", err)
			}

			return nil
		})
	}

	_ = group.Wait()
}
