package service

import (
	"context"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/domain"
)

type NotificationRepository interface {
	GetDailySummary(context.Context, domain.NotificationSchedule) (domain.DailySummary, error)
	CanSend(context.Context, domain.NotificationSchedule, domain.PushSubscriptionID) (bool, error)
}

type PushSubscriptionRepository interface {
	Revoke(context.Context, domain.UserID, domain.PushSubscriptionID) error
}

type PushSender interface {
	Send(context.Context, domain.PushMessage) error
}

type NotificationService struct {
	notifications NotificationRepository
	subscriptions PushSubscriptionRepository
	sender        PushSender
}

func NewNotificationService(
	notifications NotificationRepository,
	subscriptions PushSubscriptionRepository,
	sender PushSender,
) *NotificationService {
	return &NotificationService{
		notifications: notifications,
		subscriptions: subscriptions,
		sender:        sender,
	}
}

func (s *NotificationService) SendDaily(ctx context.Context, schedule domain.NotificationSchedule) error {
	summary, err := s.notifications.GetDailySummary(ctx, schedule)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("prepare daily notification: %w", err)
	}

	var errs []error
	for _, subscription := range summary.Subscriptions {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(errs, err)...)
		}

		if err := s.sendToSubscription(ctx, schedule, summary, subscription); err != nil {
			errs = append(errs, fmt.Errorf("subscription %v: %w", subscription.ID, err))
		}
	}

	return errors.Join(errs...)
}

func (s *NotificationService) sendToSubscription(
	ctx context.Context,
	schedule domain.NotificationSchedule,
	summary domain.DailySummary,
	subscription domain.PushSubscription,
) error {
	ttl := summary.TTL()
	if ttl == 0 {
		return nil
	}

	canSend, err := s.notifications.CanSend(ctx, schedule, subscription.ID)
	if err != nil {
		return fmt.Errorf("send to subscription: %w", err)
	}
	if !canSend {
		return nil
	}

	err = s.sender.Send(ctx, domain.PushMessage{
		Subscription: subscription,
		Payload:      summary.Payload,
		TTL:          ttl,
	})

	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrGone):
		if err := s.subscriptions.Revoke(ctx, schedule.UserID, subscription.ID); err != nil {
			return fmt.Errorf("send to subscription: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("send to subscription: %w", err)
	}
}
