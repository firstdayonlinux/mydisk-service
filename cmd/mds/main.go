package main

import (
	"log"
	"mydisk-service/internal/handlers"
	"mydisk-service/internal/storage"
	"net/http"
)

func main() {
	storage := storage.NewStorage("data/users.json")
	userHandler := handlers.NewUserHandler(storage)

	http.HandleFunc("POST /users", userHandler.CreateUser)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("failed to start server", err)
	}
}
