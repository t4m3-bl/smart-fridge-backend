-- name: ListNotificationSchedules :many
SELECT
    s.user_id,
    s.notification_time,
    s.timezone
FROM settings AS s
WHERE s.has_notifications AND EXISTS (
    SELECT 1
    FROM push_subscriptions AS sub
    WHERE sub.user_id = s.user_id
        AND sub.revoked_at IS NULL
)
ORDER BY s.user_id;

-- name: GetNotificationSummary :one
WITH notification_indicators AS (
    SELECT i.max_days
    FROM indicators AS i
    WHERE i.user_id = @user_id
      AND i.max_days IS NOT NULL
    ORDER BY i.max_days
    LIMIT 2
),
     user_schedule AS (
         SELECT
             s.user_id,
             s.timezone,
             s.notification_time,
             (now() AT TIME ZONE s.timezone) AS local_now,
             (now() AT TIME ZONE s.timezone)::date AS local_date
         FROM settings AS s
         WHERE s.user_id = @user_id
           AND s.has_notifications
           AND s.notification_time = @notification_time
           AND s.timezone = @timezone
     ),
     eligible_products AS (
         SELECT
             p.id,
             p.name,
             p.effective_expires_at,
             row_number() OVER (ORDER BY p.effective_expires_at, p.id) AS position
         FROM user_schedule AS s
                  INNER JOIN products AS p ON p.user_id = s.user_id
         WHERE p.effective_expires_at >= s.local_date
           AND EXISTS (
             SELECT 1
             FROM notification_indicators AS i
             WHERE p.effective_expires_at - s.local_date <= i.max_days
         )
     ),
     summary AS (
         SELECT
                     array_agg(name ORDER BY effective_expires_at, id)
                     FILTER (WHERE position <= 8) AS names,
                     count(*) AS total
         FROM eligible_products
     )
SELECT
    summary.names::text[] AS names,
    summary.total,
    s.local_date,
    ((s.local_date + 1)::timestamp AT TIME ZONE s.timezone)::timestamptz AS expires_at
FROM user_schedule AS s
         CROSS JOIN summary
WHERE s.local_now::time >= s.notification_time
  AND summary.total > 0;

-- name: ListActivePushSubscriptions :many
SELECT
    id,
    endpoint,
    p256dh,
    auth
FROM push_subscriptions
WHERE user_id = @user_id
    AND revoked_at IS NULL
ORDER BY id;

-- name: CanSendNotification :one
SELECT EXISTS (
    SELECT 1
    FROM push_subscriptions AS sub
        INNER JOIN settings AS s
        ON s.user_id = sub.user_id
    WHERE sub.id = @subscription_id
        AND sub.user_id = @user_id
        AND sub.revoked_at IS NULL
        AND s.has_notifications
        AND s.notification_time = @notification_time
        AND s.timezone = @timezone
) AS active;
