package main

import (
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
