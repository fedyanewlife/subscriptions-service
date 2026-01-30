package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

var db *Database = NewDB()

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/subscriptions/summary", getSummary).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", getSubscription).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", delSubscription).Methods(http.MethodDelete)
	r.HandleFunc("/subscriptions/{id}", updateSubscription).Methods(http.MethodPut)
	r.HandleFunc("/subscriptions", createSubscription).Methods(http.MethodPost)
	r.HandleFunc("/subscriptions", getAllSubscriptions).Methods(http.MethodGet)

	http.ListenAndServe("localhost:8080", r)
}
