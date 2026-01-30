package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Database struct {
	subs map[uuid.UUID]Subscription
	mu   sync.RWMutex
}

type Subscription struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewDB() *Database {
	return &Database{
		subs: make(map[uuid.UUID]Subscription),
	}
}

func (db *Database) Add(sub Subscription) {
	db.mu.Lock()
	db.subs[sub.ID] = sub
	db.mu.Unlock()
}

func (db *Database) Get(id uuid.UUID) (Subscription, bool) {
	db.mu.RLock()
	sub, exists := db.subs[id]
	db.mu.RUnlock()

	return sub, exists
}

func (db *Database) GetAll() []Subscription {
	subs := make([]Subscription, 0, len(db.subs))

	db.mu.RLock()
	for _, sub := range db.subs {
		subs = append(subs, sub)
	}
	db.mu.RUnlock()

	return subs
}

func (db *Database) Delete(id uuid.UUID) bool {
	db.mu.Lock()
	_, exists := db.subs[id]
	if exists {
		delete(db.subs, id)
	}
	db.mu.Unlock()

	return exists
}

func (db *Database) Update(id uuid.UUID, newSub Subscription) bool {
	db.mu.Lock()
	_, exists := db.subs[id]
	if exists {
		newSub.ID = id
		newSub.CreatedAt = db.subs[id].CreatedAt
		db.subs[id] = newSub
	}
	db.mu.Unlock()

	return exists
}

func (db *Database) GetSummary(userID *uuid.UUID, serviceName *string, startDate, endDate string) (int, error) {
	start, err := parseMonthYear(startDate)
	if err != nil {
		return 0, fmt.Errorf("invalid start_date: %w", err)
	}

	end, err := parseMonthYear(endDate)
	if err != nil {
		return 0, fmt.Errorf("invalid end_date: %w", err)
	}

	if !isValidDateInterval(startDate, endDate) {
		return 0, fmt.Errorf("start_date must be before end_date")
	}

	totalPrice := 0
	db.mu.RLock()
	defer db.mu.RUnlock()
	for _, sub := range db.subs {
		if userID != nil && sub.UserID != *userID {
			continue
		}

		if serviceName != nil && sub.ServiceName != *serviceName {
			continue
		}

		subStart, err := parseMonthYear(sub.StartDate)
		if err != nil {
			continue
		}

		var subEnd time.Time
		if sub.EndDate != nil {
			subEnd, err = parseMonthYear(*sub.EndDate)
			if err != nil {
				continue
			}
		} else {
			subEnd = time.Date(9999, 12, 1, 0, 0, 0, 0, time.UTC)
		}

		if subEnd.After(start) && subStart.Before(end) {
			totalPrice += sub.Price
		}
	}

	return totalPrice, nil
}
