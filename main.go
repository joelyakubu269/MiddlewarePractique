package main

import (
	"middleware-practice/handlers"
	"net/http"
)

func main() {
	http.HandleFunc("/health", handlers.HealthHandler)
	http.HandleFunc("/welcome", handlers.WelcomeHandler)
	http.HandleFunc("/process", handlers.ProcessHandler)
	http.ListenAndServe(":8080", nil)

}
