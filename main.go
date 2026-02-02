package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"subscriptions-service/config"
	"subscriptions-service/database"
	_ "subscriptions-service/docs"
	"subscriptions-service/middleware"
	"subscriptions-service/migrations"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/gorilla/mux"
)

var db *database.Database

// @title Subscriptions Service API
// @version 1.0
// @description REST API для управления подписками пользователей
// @host localhost:8080
// @BasePath /
func main() {
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	config.SetupLogger(cfg.Logging.Level)
	slog.Info("Starting subscriptions service",
		"host", cfg.Server.Host,
		"port", cfg.Server.Port,
	)

	pool, err := config.ConnectDB(&cfg.Database)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	defer pool.Close()

	db = database.NewDatabase(pool)

	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		panic(fmt.Sprintf("Failed to acquire connection: %v", err))
	}
	defer conn.Release()

	if err := migrations.RunMigrations(ctx, conn.Conn()); err != nil {
		panic(fmt.Sprintf("Failed to run migrations: %v", err))
	}

	r := mux.NewRouter()
	r.Use(middleware.Logging)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	r.HandleFunc("/subscriptions/summary", getSummary).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", getSubscription).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", delSubscription).Methods(http.MethodDelete)
	r.HandleFunc("/subscriptions/{id}", updateSubscription).Methods(http.MethodPut)
	r.HandleFunc("/subscriptions", createSubscription).Methods(http.MethodPost)
	r.HandleFunc("/subscriptions", getAllSubscriptions).Methods(http.MethodGet)

	http.ListenAndServe(cfg.Server.Host+":"+cfg.Server.Port, r)
}
