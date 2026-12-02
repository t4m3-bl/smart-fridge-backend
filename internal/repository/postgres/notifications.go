package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/repository/postgres/sqlc"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxNameRunes = 40
	tagPrefix    = "fridge-daily-"
	fridgeURL    = "/fridge"
)

type NotificationRepository struct {
	q *sqlc.Queries
}

func NewNotificationRepository(db sqlc.DBTX) *NotificationRepository {
	return &NotificationRepository{q: sqlc.New(db)}
}

func (r *NotificationRepository) ListSchedules(ctx context.Context) ([]domain.NotificationSchedule, error) {
	rows, err := r.q.ListNotificationSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list notification schedules: %w", err)
	}

	schedules := make([]domain.NotificationSchedule, 0, len(rows))
	for _, row := range rows {
		schedules = append(schedules, domain.NotificationSchedule{
			UserID:           domain.UserID(row.UserID),
			NotificationTime: durationFromPG(row.NotificationTime),
			Timezone:         row.Timezone,
		})
	}

	return schedules, nil
}

func (r *NotificationRepository) GetDailySummary(ctx context.Context, schedule domain.NotificationSchedule) (domain.DailySummary, error) {
	userID := uuid.UUID(schedule.UserID)

	row, err := r.q.GetNotificationSummary(ctx, sqlc.GetNotificationSummaryParams{
		UserID:           userID,
		NotificationTime: durationToPG(schedule.NotificationTime),
		Timezone:         schedule.Timezone,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DailySummary{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.DailySummary{}, fmt.Errorf("get notification summary: %w", err)
	}

	payload, err := buildPayload(userID, row.Names, row.Total, row.LocalDate)
	if err != nil {
		return domain.DailySummary{}, err
	}

	subs, err := r.q.ListActivePushSubscriptions(ctx, userID)
	if err != nil {
		return domain.DailySummary{}, fmt.Errorf("list push subscriptions: %w", err)
	}

	summary := domain.DailySummary{
		Payload:       payload,
		ExpiresAt:     row.ExpiresAt,
		Subscriptions: make([]domain.PushSubscription, 0, len(subs)),
	}
	for _, sub := range subs {
		summary.Subscriptions = append(summary.Subscriptions, domain.PushSubscription{
			ID:       domain.PushSubscriptionID(sub.ID),
			Endpoint: sub.Endpoint,
			P256DH:   sub.P256dh,
			Auth:     sub.Auth,
		})
	}

	return summary, nil
}

func (r *NotificationRepository) CanSend(
	ctx context.Context,
	schedule domain.NotificationSchedule,
	subscriptionID domain.PushSubscriptionID,
) (bool, error) {
	active, err := r.q.CanSendNotification(ctx, sqlc.CanSendNotificationParams{
		SubscriptionID:   uuid.UUID(subscriptionID),
		UserID:           uuid.UUID(schedule.UserID),
		NotificationTime: durationToPG(schedule.NotificationTime),
		Timezone:         schedule.Timezone,
	})
	if err != nil {
		return false, fmt.Errorf("check push subscription: %w", err)
	}

	return active, nil
}

type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
}

func buildPayload(userID uuid.UUID, names []string, total int64, localDate time.Time) ([]byte, error) {
	shown := make([]string, len(names))
	for i, name := range names {
		shown[i] = truncateRunes(name, maxNameRunes)
	}

	body := strings.Join(shown, ", ")
	if rest := total - int64(len(names)); rest > 0 {
		body += fmt.Sprintf(" и ещё %d", rest)
	}

	payload, err := json.Marshal(pushPayload{
		Title: fmt.Sprintf("Скоро истекает срок: %d", total),
		Body:  body,
		Tag:   tagPrefix + userID.String() + "-" + localDate.Format(time.DateOnly),
		URL:   fridgeURL,
	})
	if err != nil {
		return nil, fmt.Errorf("encode notification payload: %w", err)
	}

	return payload, nil
}

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}

	return string(runes[:limit]) + "…"
}

func durationToPG(d time.Duration) pgtype.Time {
	return pgtype.Time{Microseconds: d.Microseconds(), Valid: true}
}

func durationFromPG(t pgtype.Time) time.Duration {
	return time.Duration(t.Microseconds) * time.Microsecond
}
