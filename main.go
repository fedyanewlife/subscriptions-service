package main

import (
	"fmt"
	"net/http"
	"subscriptions-service/config"

	"github.com/gorilla/mux"
)

var db *Database = NewDB()

func main() {
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	pool, err := config.ConnectDB(&cfg.Database)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	defer pool.Close()

	r := mux.NewRouter()
	r.HandleFunc("/subscriptions/summary", getSummary).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", getSubscription).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", delSubscription).Methods(http.MethodDelete)
	r.HandleFunc("/subscriptions/{id}", updateSubscription).Methods(http.MethodPut)
	r.HandleFunc("/subscriptions", createSubscription).Methods(http.MethodPost)
	r.HandleFunc("/subscriptions", getAllSubscriptions).Methods(http.MethodGet)

	http.ListenAndServe(cfg.Server.Host+":"+cfg.Server.Port, r)
}
