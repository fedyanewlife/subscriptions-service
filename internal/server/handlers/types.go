package handlers

import "subscriptions-service/internal/server/database"

type Handler struct {
	db *database.Database
}

func NewHandler(db *database.Database) *Handler {
	return &Handler{db}
}
