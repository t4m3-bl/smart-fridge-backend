package domain

import (
	"time"
	"uuid"
)

type PushSubscriptionID uuid.UUID

type PushSubscription struct {
	ID       PushSubscriptionID
	Endpoint string
	P256DH   string
	Auth     string
}

type NotificationSchedule struct {
	UserID           UserID
	NotificationTime time.Duration
	Timezone         string
}

type DailySummary struct {
	Payload       []byte
	Subscriptions []PushSubscription
	ExpiresAt     time.Time
}

func (s DailySummary) TTL() time.Duration {
	return max(0, time.Until(s.ExpiresAt))
}

type PushMessage struct {
	Subscription PushSubscription
	Payload      []byte
	TTL          time.Duration
}

type PushResult struct {
	Status int
}
