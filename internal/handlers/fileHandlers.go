package handlers

import (
	"fmt"
	"mydisk-service/internal/middleware"
	"mydisk-service/internal/repository"
	"mydisk-service/internal/storage"
	"net/http"
	"path/filepath"
	"strings"
)

type FileHandler struct {
	fileStorage    *storage.FileStorage
	userRepository *repository.UserRepository
}

func NewFileHandler(fileStorage *storage.FileStorage, userRepository *repository.UserRepository) *FileHandler {
	return &FileHandler{
		fileStorage:    fileStorage,
		userRepository: userRepository,
	}
}

func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "invalid request method", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	path := r.URL.Query().Get("path")
	if strings.TrimSpace(path) == "" {
		path = "/"
	}

	cleanPath := filepath.Clean(path)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	user, err := h.userRepository.GetUserByID(userID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	r.ParseMultipartForm(150 << 20)

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "query file not found", http.StatusBadRequest)
	}
	defer file.Close()

	var fileMaxSize int64
	if user.Group == "premium" {
		fileMaxSize = 105 * 1024 * 1024
	} else {
		fileMaxSize = 55 * 1024 * 1024
	}

	if header.Size > fileMaxSize {
		http.Error(w, fmt.Sprintf("file too large to upload, max size: %d mb",
			fileMaxSize/(1024*1024)), http.StatusRequestEntityTooLarge)
		return
	}

	filepath, err := h.fileStorage.SaveFile(userID, file, header.Filename, path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(
		"file uploaded successfully: %s, size: %d bytes",
		filepath, header.Size,
	)))
}
