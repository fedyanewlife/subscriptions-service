package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"subscriptions-service/database"
	"subscriptions-service/utils"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func createSubscription(w http.ResponseWriter, r *http.Request) {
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
	case !utils.IsValidDate(req.StartDate):
		http.Error(w, "start_date must be in MM-YYYY format", http.StatusBadRequest)
		return
	}

	sub := database.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   req.StartDate,
		EndDate:     nil,
		CreatedAt:   time.Now(),
	}
	if req.EndDate != "" {
		if !utils.IsValidDate(req.EndDate) {
			http.Error(w, "end_date must be in MM-YYYY format", http.StatusBadRequest)
			return
		}

		if !utils.IsValidDateInterval(req.StartDate, req.EndDate) {
			http.Error(w, "end_date must be after start_date", http.StatusBadRequest)
			return
		}

		sub.EndDate = &req.EndDate
	}

	if err := db.Add(r.Context(), sub); err != nil {
		slog.Error("Failed to create subscription",
			"error", err,
			"service", req.ServiceName,
			"user_id", req.UserID,
		)
		http.Error(w, "Failed to create subscription", http.StatusInternalServerError)
		return
	}

	slog.Info("Subscription created",
		"id", sub.ID,
		"service", sub.ServiceName,
		"price", sub.Price,
		"user_id", sub.UserID,
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

func getSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idVar := vars["id"]

	id, err := uuid.Parse(idVar)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	sub, err := db.Get(r.Context(), id)
	if err != nil {
		if err == database.ErrNotFound {
			http.Error(w, "Subscription not found", http.StatusNotFound)
		} else {
			slog.Error("Database error", "error", err, "id", id)
			http.Error(w, "Internal error", http.StatusInternalServerError)
		}
		return
	}

	slog.Info("Subscription got",
		"id", sub.ID,
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func getAllSubscriptions(w http.ResponseWriter, r *http.Request) {
	subs, err := db.GetAll(r.Context())
	if err != nil {
		slog.Error("Database error", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	slog.Info("Subscriptions got",
		"number", len(subs),
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

func updateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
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
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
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
	case !utils.IsValidDate(req.StartDate):
		http.Error(w, "start_date must be in MM-YYYY format", http.StatusBadRequest)
		return
	}

	updatedSub := database.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   req.StartDate,
		EndDate:     nil,
	}
	if req.EndDate != "" {
		if !utils.IsValidDate(req.EndDate) {
			http.Error(w, "end_date must be in MM-YYYY format", http.StatusBadRequest)
			return
		}

		if !utils.IsValidDateInterval(req.StartDate, req.EndDate) {
			http.Error(w, "start_date must be before end_date", http.StatusBadRequest)
			return
		}

		updatedSub.EndDate = &req.EndDate
	}

	err = db.Update(r.Context(), id, updatedSub)
	if err != nil {
		if err == database.ErrNotFound {
			http.Error(w, "Subscription not found", http.StatusNotFound)
		} else {
			slog.Error("Database error", "error", err, "id", id)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	updatedSub, err = db.Get(r.Context(), id)
	if err != nil {
		slog.Error("Database error", "error", err, "id", id)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	slog.Info("Subscription updated",
		"id", id,
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedSub)
}

func delSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	err = db.Delete(r.Context(), id)
	if err != nil {
		if err == database.ErrNotFound {
			http.Error(w, "Subscription not found", http.StatusNotFound)
		} else {
			slog.Error("Database error", "error", err, "id", id)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	slog.Info("Subscription deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

func getSummary(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	var (
		val         string
		userID      *uuid.UUID
		serviceName *string
	)

	val = query.Get("user_id")
	if val != "" {
		parsedID, err := uuid.Parse(val)
		if err != nil {
			http.Error(w, "Invalid user_id format", http.StatusBadRequest)
			return
		}
		userID = &parsedID
	}

	val = query.Get("service_name")
	if val != "" {
		serviceName = &val
	}

	startMonthYear := query.Get("start_date")
	endMonthYear := query.Get("end_date")

	if startMonthYear == "" || endMonthYear == "" {
		http.Error(w, "dates are required", http.StatusBadRequest)
		return
	}

	totalPrice, err := db.GetSummary(r.Context(), userID, serviceName, startMonthYear, endMonthYear)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	filters := map[string]interface{}{
		"start_date": startMonthYear,
		"end_date":   endMonthYear,
	}
	if userID != nil {
		filters["user_id"] = *userID
	}
	if serviceName != nil {
		filters["service_name"] = *serviceName
	}

	response := map[string]interface{}{
		"total_price": totalPrice,
		"filters":     filters,
	}

	slog.Info("Summary calculated",
		"total_price", totalPrice,
		"filters", filters,
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
