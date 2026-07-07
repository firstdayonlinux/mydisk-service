package handlers

import (
	"encoding/json"
	"mydisk-service/internal/middleware"
	"mydisk-service/internal/storage"
	"net/http"
	"strings"
)

type TreeHandler struct {
	storage *storage.TreeStorage
}

func NewTreeHandler(storage *storage.TreeStorage) *TreeHandler {
	return &TreeHandler{storage: storage}
}

func (h *TreeHandler) GetUserTree(w http.ResponseWriter, r *http.Request) {

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "user not auth", http.StatusInternalServerError)
		return
	}

	path := r.URL.Query().Get("path")
	if strings.TrimSpace(path) == "" {
		path = "/"
	}

	tree, err := h.storage.GetUserTree(userID, path)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "user directory not found" {
			status = http.StatusBadRequest
		} else if strings.Contains(err.Error(), "path not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "not a directory") {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(tree); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
