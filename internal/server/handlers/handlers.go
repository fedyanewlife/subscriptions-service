package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"subscriptions-service/internal/server/database"
	"subscriptions-service/internal/server/utils"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// CreateSubscription создаёт новую подписку
// @Summary Создание подписки
// @Description Создаёт новую запись о подписке пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body object true "Данные подписки" { "service_name": "string", "price": 0, "user_id": "uuid", "start_date": "MM-YYYY", "end_date": "MM-YYYY" }
// @Success 201 {object} database.Subscription
// @Failure 400 {string} string "Неверные данные"
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions [post]
func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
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

	if err := h.db.Add(r.Context(), sub); err != nil {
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

// GetSubscription возвращает подписку по ID
// @Summary Получение подписки
// @Description Возвращает подписку по её идентификатору
// @Tags subscriptions
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 {object} database.Subscription
// @Failure 400 {string} string "Неверный формат ID"
// @Failure 404 {string} string "Подписка не найдена"
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions/{id} [get]
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idVar := vars["id"]

	id, err := uuid.Parse(idVar)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	sub, err := h.db.Get(r.Context(), id)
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

// GetAllSubscriptions возвращает список всех подписок
// @Summary Список подписок
// @Description Возвращает все подписки в системе
// @Tags subscriptions
// @Produce json
// @Success 200 {array} database.Subscription
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions [get]
func (h *Handler) GetAllSubscriptions(w http.ResponseWriter, r *http.Request) {
	subs, err := h.db.GetAll(r.Context())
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

// UpdateSubscription обновляет подписку
// @Summary Обновление подписки
// @Description Обновляет существующую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Param input body object true "Обновлённые данные" example({"service_name": "Netflix Premium", "price": 500, "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "start_date": "02-2024"})
// @Success 200 {object} database.Subscription
// @Failure 400 {string} string "Неверные данные"
// @Failure 404 {string} string "Подписка не найдена"
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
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

	err = h.db.Update(r.Context(), id, updatedSub)
	if err != nil {
		if err == database.ErrNotFound {
			http.Error(w, "Subscription not found", http.StatusNotFound)
		} else {
			slog.Error("Database error", "error", err, "id", id)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	updatedSub, err = h.db.Get(r.Context(), id)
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

// DeleteSubscription удаляет подписку
// @Summary Удаление подписки
// @Description Удаляет подписку по её идентификатору
// @Tags subscriptions
// @Param id path string true "ID подписки (UUID)"
// @Success 204 "Успешное удаление"
// @Failure 400 {string} string "Неверный формат ID"
// @Failure 404 {string} string "Подписка не найдена"
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions/{id} [delete]
func (h *Handler) DelSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	err = h.db.Delete(r.Context(), id)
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

// GetSummary возвращает суммарную стоимость подписок
// @Summary Суммарная стоимость
// @Description Возвращает сумму стоимостей подписок за указанный период с фильтрацией
// @Tags analytics
// @Produce json
// @Param user_id query string false "ID пользователя (UUID)"
// @Param service_name query string false "Название сервиса"
// @Param start_date query string true "Начало периода (MM-YYYY)"
// @Param end_date query string true "Конец периода (MM-YYYY)"
// @Success 200 {object} object{total_price=int,filters=object}
// @Failure 400 {string} string "Неверные параметры"
// @Failure 500 {string} string "Внутренняя ошибка"
// @Router /subscriptions/summary [get]
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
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

	totalPrice, err := h.db.GetSummary(r.Context(), userID, serviceName, startMonthYear, endMonthYear)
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
