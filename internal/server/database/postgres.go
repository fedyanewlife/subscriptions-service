package database

import (
	"context"
	"fmt"
	"subscriptions-service/internal/server/utils"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool *pgxpool.Pool
}

func NewDatabase(pool *pgxpool.Pool) *Database {
	return &Database{pool}
}

func (db *Database) Add(ctx context.Context, sub Subscription) error {
	startDate, err := utils.ParseMonthYear(sub.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start_date: %w", err)
	}

	var endDate *time.Time
	if sub.EndDate != nil {
		ed, err := utils.ParseMonthYear(*sub.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date: %w", err)
		}
		endDate = &ed
	}

	_, err = db.pool.Exec(ctx, createSubscriptionQuery,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		startDate,
		endDate,
		sub.CreatedAt,
	)

	return err
}

func (db *Database) Get(ctx context.Context, id uuid.UUID) (Subscription, error) {
	var sub Subscription
	var endDate *string

	err := db.pool.QueryRow(ctx, getSubscriptionQuery, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
		&sub.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return Subscription{}, ErrNotFound
		}
		return Subscription{}, fmt.Errorf("get subscription: %w", err)
	}

	sub.EndDate = endDate
	return sub, nil
}

func (db *Database) GetAll(ctx context.Context) ([]Subscription, error) {
	rows, err := db.pool.Query(ctx, getAllSubscriptionsQuery)
	if err != nil {
		return nil, fmt.Errorf("get all subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []Subscription
	for rows.Next() {
		var sub Subscription
		var endDate *string

		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&endDate,
			&sub.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}

		sub.EndDate = endDate
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}

func (db *Database) Update(ctx context.Context, id uuid.UUID, sub Subscription) error {
	startDate, err := utils.ParseMonthYear(sub.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start_date: %w", err)
	}

	var endDate *time.Time
	if sub.EndDate != nil {
		ed, err := utils.ParseMonthYear(*sub.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date: %w", err)
		}
		endDate = &ed
	}

	result, err := db.pool.Exec(ctx, updateSubscriptionQuery,
		id,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		startDate,
		endDate,
	)
	if err != nil {
		return fmt.Errorf("update subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (db *Database) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := db.pool.Exec(ctx, deleteSubscriptionQuery, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (db *Database) GetSummary(
	ctx context.Context,
	userID *uuid.UUID,
	serviceName *string,
	startMonthYear, endMonthYear string,
) (int, error) {

	startDate, err := utils.ParseMonthYear(startMonthYear)
	if err != nil {
		return 0, fmt.Errorf("invalid start_date: %w", err)
	}

	endDate, err := utils.ParseMonthYear(endMonthYear)
	if err != nil {
		return 0, fmt.Errorf("invalid end_date: %w", err)
	}

	if !utils.IsValidDateInterval(startMonthYear, endMonthYear) {
		return 0, fmt.Errorf("start_date must be before end_date")
	}

	var totalPrice int
	err = db.pool.QueryRow(ctx, getSummaryQuery, userID, serviceName, startDate, endDate).Scan(&totalPrice)
	if err != nil {
		return 0, fmt.Errorf("get summary: %w", err)
	}

	return totalPrice, nil
}
