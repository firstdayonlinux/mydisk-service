package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type DirStorage struct {
	basePath string
}

func NewDirStorage(basePath string) *DirStorage {
	os.MkdirAll(basePath, 0755)
	return &DirStorage{basePath: basePath}
}

func (s *DirStorage) CreateDir(userID uuid.UUID, dirPath, dirName string) (string, error) {
	// fullDirPath := filepath.Join(s.basePath, userID.String(), dirPath, dirName)
	userDir := filepath.Join(s.basePath, userID.String(), dirPath)

	fullDirPath, err := GenerateUniqueName(userDir, dirName)
	if err != nil {
		return "", fmt.Errorf("failed to create unique dir: %w", err)
	}

	if err := os.MkdirAll(fullDirPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create dir: %w", err)
	}

	return fullDirPath, nil
}
