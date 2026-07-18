package main

import (
	"log"
	"mydisk-service/internal/config"
	"mydisk-service/internal/database"
	handlers "mydisk-service/internal/handlers/http"
	"mydisk-service/internal/middleware"
	"mydisk-service/internal/repository"
	"mydisk-service/internal/service"
	"mydisk-service/internal/storage"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}
	baseURL := os.Getenv("BASE_URL")
	repo, err := database.New()
	if err != nil {
		log.Fatalf("failed to connct to db: %v", err)
	}
	defer repo.Close()

	userRepo := repository.NewUserRepository(repo.DB)
	fileRepo := repository.NewFileRepository(repo.DB)
	shareRepo := repository.NewShareRepository(repo.DB)

	fileStorage := storage.NewFileStorage(config.UsersFilesPath)

	authService := service.NewAuthService(userRepo)
	shareService := service.NewShareService(shareRepo, fileRepo, baseURL)

	userHandler := handlers.NewUserHandler(authService)
	shareHandler := handlers.NewShareHandler(shareService, fileStorage, fileRepo)

	fileHandler := handlers.NewFileHandler(fileStorage, userRepo, fileRepo)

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

	http.HandleFunc("GET /share/{token}", shareHandler.DownloadByTokenHandler)
	http.HandleFunc("POST /api/files/{file_id}/share", middleware.AuthMiddleware(http.HandlerFunc(shareHandler.CreateShareHandler)).ServeHTTP)
	http.HandleFunc("DELETE /api/shares/{token}", middleware.AuthMiddleware(http.HandlerFunc(shareHandler.DeleteShareHandler)).ServeHTTP)
	http.HandleFunc("GET /api/files/{file_id}/shares", middleware.AuthMiddleware(http.HandlerFunc(shareHandler.GetSharesByFileIDHandler)).ServeHTTP)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("failed to start server", err)
	}
}
