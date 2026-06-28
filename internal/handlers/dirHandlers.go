package handlers

import (
	"encoding/json"
	"mydisk-service/internal/storage"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type CreateDirRequest struct {
	DirPath string `json:"dir_path"`
	DirName string `json:"dir_name"`
}

type CreateDirResponse struct {
	FullPath string `json:"full_path"`
}

type DirHandler struct {
	dirStorage *storage.DirStorage
}

func NewDirHandler(dirStorage *storage.DirStorage) *DirHandler {
	return &DirHandler{
		dirStorage: dirStorage,
	}
}

func (h *DirHandler) CreateNewDir(w http.ResponseWriter, r *http.Request) {
	var req CreateDirRequest

	if r.Method != "POST" {
		http.Error(w, "method must be POST", http.StatusMethodNotAllowed)
		return
	}

	userdIDStr := r.URL.Query().Get("id")
	userID, err := uuid.Parse(userdIDStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.DirName) == "" {
		http.Error(w, "dir name must be not nil", http.StatusBadRequest)
		return
	}

	fullPath, err := h.dirStorage.CreateDir(userID, req.DirPath, req.DirName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	resp := CreateDirResponse{FullPath: fullPath}
	json.NewEncoder(w).Encode(resp)
}
