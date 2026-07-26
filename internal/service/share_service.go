package service

import (
	"database/sql"
	"errors"
	"fmt"
	"mydisk-service/internal/models"
	"mydisk-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

type ShareService struct {
	shareRepo *repository.ShareRepository
	fileRepo  *repository.FileRepository
	baseURL   string
}

func NewShareService(
	shareRepo *repository.ShareRepository,
	fileRepo *repository.FileRepository,
	baseURL string,
) *ShareService {
	return &ShareService{
		shareRepo: shareRepo,
		fileRepo:  fileRepo,
		baseURL:   baseURL,
	}
}

func (s *ShareService) CreateShare(
	userID uuid.UUID,
	fileID uuid.UUID,
	expires int,
) (*models.ShareResponse, error) {

	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("file not found")
		}
		return nil, fmt.Errorf("failed to check file existence: %w", err)
	}
	if file.UserID != userID {
		return nil, fmt.Errorf("user does not have access to this file")
	}

	token := uuid.New().String()

	var expiresAt *time.Time
	if expires > 0 {
		t := time.Now().Add(time.Duration(expires) * 24 * time.Hour)
		expiresAt = &t
	}

	share := &models.Share{
		FileID:    fileID,
		Token:     token,
		ExpiresAt: expiresAt,
		IsActive:  true,
	}

	createdShare, err := s.shareRepo.CreateShare(share)
	if err != nil {
		return nil, fmt.Errorf("failed to create share: %w", err)
	}

	shareURL := fmt.Sprintf("%s/share/%s", s.baseURL, token)

	return &models.ShareResponse{
		ID:        createdShare.ID,
		FileID:    createdShare.FileID,
		Token:     createdShare.Token,
		ShareURL:  shareURL,
		CreatedAt: createdShare.CreatedAt,
		ExpiresAt: createdShare.ExpiresAt,
		IsActive:  createdShare.IsActive,
	}, nil
}
func (s *ShareService) GetShareByToken(token string) (*models.Share, error) {
	share, err := s.shareRepo.GetShareByToken(token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("share link not found")
		}
		return nil, fmt.Errorf("failed to get share: %w", err)
	}

	if !share.IsActive {
		return nil, fmt.Errorf("share link is not active")
	}

	if share.ExpiresAt != nil && time.Now().After(*share.ExpiresAt) {
		return nil, fmt.Errorf("share link has expired")
	}

	return share, nil
}

func (s *ShareService) DeleteShare(userID uuid.UUID, token string) error {
	share, err := s.shareRepo.GetShareByToken(token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("share link not found")
		}
		return fmt.Errorf("failed to get share: %w", err)
	}

	file, err := s.fileRepo.GetFileByID(share.FileID)
	if err != nil {
		return fmt.Errorf("failed to get file: %w", err)
	}
	if file.UserID != userID {
		return fmt.Errorf("user does not have access to this file")
	}

	return s.shareRepo.DeleteShare(token)
}

func (s *ShareService) GetSharesByFileID(userID uuid.UUID, fileID uuid.UUID) ([]models.Share, error) {
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("file not found")
		}
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	if file.UserID != userID {
		return nil, fmt.Errorf("user does not have access to this file")
	}

	return s.shareRepo.GetSharesByFileID(fileID)
}
