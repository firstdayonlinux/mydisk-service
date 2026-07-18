package handlers

import (
	"encoding/json"
	"fmt"
	"mydisk-service/internal/middleware"
	"mydisk-service/internal/models"
	"mydisk-service/internal/repository"
	"mydisk-service/internal/service"
	"mydisk-service/internal/storage"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type ShareHandler struct {
	shareService *service.ShareService
	fileStorage  *storage.FileStorage
	fileRepo     *repository.FileRepository
}

func NewShareHandler(
	shareService *service.ShareService,
	fileStorage *storage.FileStorage,
	fileRepository *repository.FileRepository,
) *ShareHandler {
	return &ShareHandler{
		shareService: shareService,
		fileStorage:  fileStorage,
		fileRepo:     fileRepository,
	}
}

func (h *ShareHandler) CreateShareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	fileIDStr := pathParts[3] // files/{file_id}/share
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		http.Error(w, "Invalid file ID", http.StatusBadRequest)
		return
	}

	var req models.ShareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Expires = 7
	}

	if req.Expires < 0 {
		http.Error(w, "expires must be >= 0", http.StatusBadRequest)
		return
	}

	// Вызываем сервис
	share, err := h.shareService.CreateShare(userID, fileID, req.Expires)
	if err != nil {
		if strings.Contains(err.Error(), "file not found") {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "user does not have access") {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to create share: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    share,
	})
}

func (h *ShareHandler) DownloadByTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	token := pathParts[2]
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	share, err := h.shareService.GetShareByToken(token)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Share link not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "not active") || strings.Contains(err.Error(), "expired") {
			http.Error(w, "Share link is not active or expired", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to get share: %v", err), http.StatusInternalServerError)
		return
	}

	file, err := h.fileRepo.GetFileByID(share.FileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	fileInfo, err := os.Stat(file.Path)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "File not found on disk", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to access file", http.StatusInternalServerError)
		return
	}

	fileHandle, err := os.Open(file.Path)
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer fileHandle.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.Name))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))

	http.ServeContent(w, r, file.Name, fileInfo.ModTime(), fileHandle)
}

func (h *ShareHandler) DeleteShareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	token := pathParts[3]
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	err := h.shareService.DeleteShare(userID, token)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Share link not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "user does not have access") {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to delete share: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ShareHandler) GetSharesByFileIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	fileIDStr := pathParts[3]
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		http.Error(w, "Invalid file ID", http.StatusBadRequest)
		return
	}

	shares, err := h.shareService.GetSharesByFileID(userID, fileID)
	if err != nil {
		if strings.Contains(err.Error(), "file not found") {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "user does not have access") {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to get shares: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    shares,
	})
}
