package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GenerateUniqueName(userDir, fileName string) (string, error) {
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
