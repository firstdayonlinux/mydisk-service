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

// CreateShareHandler - создание ссылки на файл
// POST /api/files/{file_id}/share
func (h *ShareHandler) CreateShareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем userID из контекста
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем file_id из URL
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

	// Парсим тело запроса
	var req models.ShareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Если тело пустое - используем значения по умолчанию
		req.Expires = 7 // 7 дней по умолчанию
	}

	// Валидация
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

	// Возвращаем ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    share,
	})
}

// DownloadByTokenHandler - скачивание файла по ссылке
// GET /share/{token}
func (h *ShareHandler) DownloadByTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем token из URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	token := pathParts[2] // share/{token}
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	// Получаем информацию о ссылке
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

	// Получаем информацию о файле
	file, err := h.fileRepo.GetFileByID(share.FileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Проверяем, что файл существует на диске
	fileInfo, err := os.Stat(file.Path)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "File not found on disk", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to access file", http.StatusInternalServerError)
		return
	}

	// Открываем файл
	fileHandle, err := os.Open(file.Path)
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer fileHandle.Close()

	// Устанавливаем заголовки для скачивания
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.Name))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))

	// Отдаем файл
	http.ServeContent(w, r, file.Name, fileInfo.ModTime(), fileHandle)
}

// DeleteShareHandler - отзыв ссылки
// DELETE /api/shares/{token}
func (h *ShareHandler) DeleteShareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем userID из контекста
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем token из URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	token := pathParts[3] // api/shares/{token}
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	// Вызываем сервис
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

	// Возвращаем успех
	w.WriteHeader(http.StatusNoContent)
}

// GetSharesByFileIDHandler - получение списка ссылок для файла
// GET /api/files/{file_id}/shares
func (h *ShareHandler) GetSharesByFileIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем userID из контекста
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем file_id из URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	fileIDStr := pathParts[3] // files/{file_id}/shares
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		http.Error(w, "Invalid file ID", http.StatusBadRequest)
		return
	}

	// Вызываем сервис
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

	// Возвращаем ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    shares,
	})
}
