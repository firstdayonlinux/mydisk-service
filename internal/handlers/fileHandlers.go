package handlers

import (
	"fmt"
	"mydisk-service/internal/storage"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type FileHandler struct {
	fileStorage *storage.FileStorage
	userStorage *storage.Storage
}

func NewFileHandler(fileStorage *storage.FileStorage, userStorage *storage.Storage) *FileHandler {
	return &FileHandler{
		fileStorage: fileStorage,
		userStorage: userStorage,
	}
}

func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "invalid request method", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("id")
	if userIDStr == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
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

	user, err := h.userStorage.GetUserByID(userID)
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
