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

func (s *FileStorage) SaveFile(userID uuid.UUID, file io.Reader, fileName string) (string, error) {
	filePath := filepath.Join(s.basePath, userID.String(), fileName)

	newFile, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer newFile.Close()

	if _, err := io.Copy(newFile, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return filePath, nil
}
