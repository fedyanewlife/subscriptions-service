package database

const (
	createSubscriptionQuery = `INSERT INTO subscriptions 
(id, service_name, price, user_id, start_date, end_date, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

	getSubscriptionQuery = `SELECT id, service_name, price, user_id, 
TO_CHAR(start_date, 'MM-YYYY') as start_date,
TO_CHAR(end_date, 'MM-YYYY') as end_date,
created_at
FROM subscriptions 
WHERE id = $1`

	getAllSubscriptionsQuery = `SELECT id, service_name, price, user_id,
TO_CHAR(start_date, 'MM-YYYY') as start_date,
TO_CHAR(end_date, 'MM-YYYY') as end_date,
created_at
FROM subscriptions
ORDER BY created_at DESC`

	updateSubscriptionQuery = `UPDATE subscriptions 
SET service_name = $2, price = $3, user_id = $4, 
start_date = $5, end_date = $6
WHERE id = $1`

	deleteSubscriptionQuery = `DELETE FROM subscriptions WHERE id = $1`

	getSummaryQuery = `SELECT COALESCE(SUM(price), 0) as total
FROM subscriptions
WHERE 
($1::uuid IS NULL OR user_id = $1) AND
($2::text IS NULL OR service_name = $2) AND
start_date <= $4 AND
(end_date IS NULL OR end_date >= $3)`
)
