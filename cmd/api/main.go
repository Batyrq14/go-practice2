package main

import (
	"fmt"
	"log"
	"net/http"

	"go-practice2/internal/handlers"
	"go-practice2/middleware"
)

func main() {
	mux := http.NewServeMux()

	// Routes
	mux.Handle("/user", middleware.Auth(http.HandlerFunc(handlers.UserHandler)))

	// Server setup
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Server started on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server error: ", err)
	}
}
