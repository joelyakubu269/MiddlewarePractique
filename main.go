package main

import (
	"log"
	"middleware-practice/handlers"
	"middleware-practice/middleware"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handlers.HealthHandler)
	mux.HandleFunc("/welcome", handlers.WelcomeHandler)
	mux.HandleFunc("/process", handlers.ProcessHandler)
	log.Fatal(http.ListenAndServe(
		":8080",
		middleware.LoggerMiddleware(mux)))

}
