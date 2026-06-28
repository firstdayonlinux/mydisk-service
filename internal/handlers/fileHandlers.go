package handlers

import (
	"fmt"
	"mydisk-service/internal/storage"
	"net/http"

	"github.com/google/uuid"
)

type FileHandler struct {
	fileStorage *storage.FileStorage
}

func NewFileHandler(fileStorage *storage.FileStorage) *FileHandler {
	return &FileHandler{
		fileStorage: fileStorage,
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

	r.ParseMultipartForm(10 << 20)

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "query file not found", http.StatusBadRequest)
	}
	defer file.Close()

	filepath, err := h.fileStorage.SaveFile(userID, file, header.Filename)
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
