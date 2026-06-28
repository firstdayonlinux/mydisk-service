package handlers

import (
	"encoding/json"
	"mydisk-service/internal/domain/models"
	"mydisk-service/internal/storage"
	"net/http"
)

type CreateUserRequest struct {
	Email string `json:"email"`
}

type UserHandlers struct {
	storage *storage.Storage
}

func NewUserHandler(storage *storage.Storage) *UserHandlers {
	return &UserHandlers{
		storage: storage,
	}
}

func (h *UserHandlers) CreateUser(w http.ResponseWriter, r *http.Request) {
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
