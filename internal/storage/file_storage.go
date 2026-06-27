package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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
	userDir := filepath.Join(s.basePath, userID.String())
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create user dir: %w", err)
	}

	filePath, err := s.generateUniqueName(userDir, fileName)
	if err != nil {
		return "", fmt.Errorf("failed to create unique name: %w", err)
	}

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

func (s *FileStorage) generateUniqueName(userDir, fileName string) (string, error) {
	filePath := filepath.Join(userDir, fileName)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return filePath, nil
	}

	ext := filepath.Ext(fileName)
	nameWOext := strings.TrimSuffix(fileName, ext)

	for i := 1; ; i++ {
		newFileName := fmt.Sprintf("%s(%d)%s", nameWOext, i, ext)
		newPath := filepath.Join(userDir, newFileName)

		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath, nil
		}
	}
}
