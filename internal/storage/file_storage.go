package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type FileStorage struct {
	basePath string
}

func NewFileStorage(basePath string) *FileStorage {
	os.MkdirAll(basePath, 0755)
	return &FileStorage{
		basePath: basePath,
	}
}

func (s *FileStorage) SaveFile(userID uuid.UUID, file io.Reader, fileName, filePath string) (string, error) {
	userDir := filepath.Join(s.basePath, userID.String(), filePath)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create user dir: %w", err)
	}

	fullFilePath, err := GenerateUniqueName(userDir, fileName)
	if err != nil {
		return "", fmt.Errorf("failed to create unique name: %w", err)
	}

	newFile, err := os.Create(fullFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer newFile.Close()

	if _, err := io.Copy(newFile, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return fullFilePath, nil
}

func (s *FileStorage) GetFilePath(userID uuid.UUID, filePath string) string {
	return filepath.Join(s.basePath, userID.String(), filePath)
}
