package handlers

import (
	"encoding/json"
	"fmt"
	"mydisk-service/internal/domain/models"
	"mydisk-service/internal/storage"
	"net/http"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Email string `json:"email"`
}

type Handlers struct {
	storage *storage.Storage
}

func NewUserHandler(storage *storage.Storage) *Handlers {
	return &Handlers{
		storage: storage,
	}
}

type FileHandler struct {
	fileStorage *storage.FileStorage
}

func NewFileHandler(fileStorage *storage.FileStorage) *FileHandler {
	return &FileHandler{
		fileStorage: fileStorage,
	}
}

func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user := models.NewUser(req.Email)

	if err := h.storage.SaveUser(user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user.ID)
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
