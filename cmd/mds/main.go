package main

import (
	"log"
	"mydisk-service/internal/config"
	"mydisk-service/internal/handlers"
	"mydisk-service/internal/storage"
	"net/http"
)

func main() {
	userStorage := storage.NewStorage(config.UsersDataFile)
	userHandler := handlers.NewUserHandler(userStorage)

	fileStorage := storage.NewFileStorage(config.UsersFilesPath)
	fileHandler := handlers.NewFileHandler(fileStorage, userStorage)

	dirStorage := storage.NewDirStorage(config.UsersFilesPath)
	dirHandler := handlers.NewDirHandler(dirStorage)

	treeStorage := storage.NewTreeStorage(config.UsersFilesPath)
	treeHandler := handlers.NewTreeHandler(treeStorage)

	http.HandleFunc("GET /tree", treeHandler.GetUserTree)
	http.HandleFunc("POST /newdir", dirHandler.CreateNewDir)
	http.HandleFunc("POST /users", userHandler.CreateUser)
	http.HandleFunc("POST /upload", fileHandler.UploadFile)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("failed to start server", err)
	}
}
