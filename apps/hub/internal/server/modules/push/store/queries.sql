-- name: InsertSubscription :exec
INSERT INTO push_subscriptions (id, user_id, endpoint, p256dh, auth, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO NOTHING;

-- name: DeleteSubscription :exec
DELETE FROM push_subscriptions WHERE id = $1;

-- name: SubscriptionsOfUser :many
SELECT * FROM push_subscriptions WHERE user_id = $1 ORDER BY created_at, id;

-- name: SubscriptionsOfUserOrEndpoint :many
-- What a decision about registering a browser needs: the person's own subscriptions and whoever holds the endpoint.
SELECT * FROM push_subscriptions WHERE user_id = $1 OR endpoint = $2 ORDER BY created_at, id;

-- name: SubscriptionByID :one
SELECT * FROM push_subscriptions WHERE id = $1;
