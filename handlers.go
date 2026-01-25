package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func createSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ServiceName string `json:"service_name"`
		Price       int    `json:"price"`
		UserID      string `json:"user_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	switch {
	case err != nil:
		http.Error(w, "Invalid user_id format", http.StatusBadRequest)
		return
	case req.ServiceName == "":
		http.Error(w, "service_name is required", http.StatusBadRequest)
		return
	case req.Price <= 0:
		http.Error(w, "price must be positive", http.StatusBadRequest)
		return
	case req.StartDate == "":
		http.Error(w, "start_date is required", http.StatusBadRequest)
		return
	}

	sub := Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   req.StartDate,
		EndDate:     nil,
		CreatedAt:   time.Now(),
	}
	if req.EndDate != "" {
		sub.EndDate = &req.EndDate
	}

	db.Add(sub)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}
