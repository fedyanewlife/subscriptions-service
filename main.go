package main

import "net/http"

var db *Database = NewDB()

func main() {
	http.HandleFunc("/subscriptions", createSubscription)
	http.ListenAndServe("localhost:8080", nil)
}
