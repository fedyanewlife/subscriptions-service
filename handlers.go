package main

import (
	"encoding/json"
	"net/http"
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
	case !isValidDate(req.StartDate):
		http.Error(w, "start_date must be in MM-YYYY format", http.StatusBadRequest)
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
		if !isValidDate(req.EndDate) {
			http.Error(w, "end_date must be in MM-YYYY format", http.StatusBadRequest)
			return
		}

		if !isValidDateInterval(req.StartDate, req.EndDate) {
			http.Error(w, "end_date must be after start_date", http.StatusBadRequest)
			return
		}

		sub.EndDate = &req.EndDate
	}

	db.Add(sub)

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

	sub, exists := db.Get(id)
	if !exists {
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func getAllSubscriptions(w http.ResponseWriter, r *http.Request) {
	subs := db.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

func delSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	deleted := db.Delete(id)
	if !deleted {
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
	case !isValidDate(req.StartDate):
		http.Error(w, "start_date must be in MM-YYYY format", http.StatusBadRequest)
		return
	}

	newSub := Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   req.StartDate,
		EndDate:     nil,
	}
	if req.EndDate != "" {
		if !isValidDate(req.EndDate) {
			http.Error(w, "end_date must be in MM-YYYY format", http.StatusBadRequest)
			return
		}

		if !isValidDateInterval(req.StartDate, req.EndDate) {
			http.Error(w, "start_date must be before end_date", http.StatusBadRequest)
			return
		}

		newSub.EndDate = &req.EndDate
	}

	updated := db.Update(id, newSub)
	if !updated {
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}

	newSub, _ = db.Get(id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newSub)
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

	startDate := query.Get("start_date")
	endDate := query.Get("end_date")

	if startDate == "" || endDate == "" {
		http.Error(w, "dates are required", http.StatusBadRequest)
		return
	}

	totalPrice, err := db.GetSummary(userID, serviceName, startDate, endDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	filters := map[string]interface{}{
		"start_date": startDate,
		"end_date":   endDate,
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
