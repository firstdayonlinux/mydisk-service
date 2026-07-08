package main

import (
	"log"
	"mydisk-service/internal/auth"
	"mydisk-service/internal/config"
	"mydisk-service/internal/database"
	"mydisk-service/internal/handlers"
	"mydisk-service/internal/middleware"
	"mydisk-service/internal/repository"
	"mydisk-service/internal/storage"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}

	repo, err := database.New()
	if err != nil {
		log.Fatalf("failed to connct to db: %v", err)
	}
	defer repo.Close()

	userRepo := repository.NewUserRepository(repo.DB)
	authService := auth.NewAuthService(userRepo)
	userHandler := handlers.NewUserHandler(authService)

	fileStorage := storage.NewFileStorage(config.UsersFilesPath)
	fileHandler := handlers.NewFileHandler(fileStorage, userRepo)

	dirStorage := storage.NewDirStorage(config.UsersFilesPath)
	dirHandler := handlers.NewDirHandler(dirStorage)

	treeStorage := storage.NewTreeStorage(config.UsersFilesPath)
	treeHandler := handlers.NewTreeHandler(treeStorage)

	http.HandleFunc("POST /register", userHandler.Register)
	http.HandleFunc("POST /login", userHandler.LoginUser)

	http.HandleFunc("GET /tree", middleware.AuthMiddleware(http.HandlerFunc(treeHandler.GetUserTree)).ServeHTTP)
	http.HandleFunc("POST /newdir", middleware.AuthMiddleware(http.HandlerFunc(dirHandler.CreateNewDir)).ServeHTTP)
	http.HandleFunc("POST /upload", middleware.AuthMiddleware(http.HandlerFunc(fileHandler.UploadFile)).ServeHTTP)
	http.HandleFunc("POST /passchange", middleware.AuthMiddleware(http.HandlerFunc(userHandler.ChangeUserPassword)).ServeHTTP)
	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("failed to start server", err)
	}
}
