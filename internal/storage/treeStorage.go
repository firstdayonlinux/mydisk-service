package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type TreeStorage struct {
	basePath string
}

func NewTreeStorage(basePath string) *TreeStorage {
	os.MkdirAll(basePath, 0755)
	return &TreeStorage{basePath: basePath}
}

type Node struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Size     int64  `json:"size,omitempty"`
	Children []Node `json:"children,omitempty"`
}

func (s *TreeStorage) GetUserTree(userID uuid.UUID, path string) (Node, error) {
	userDir := filepath.Join(s.basePath, userID.String())

	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		return Node{}, fmt.Errorf("user directory not found")
	}

	targetPath, err := s.preparePath(userDir, path)
	if err != nil {
		return Node{}, err
	}

	rootName := filepath.Base(targetPath)
	root := Node{
		Name:     rootName,
		Type:     "directory",
		Children: []Node{},
	}

	nodeMap := map[string]*Node{
		targetPath: &root,
	}

	err = filepath.WalkDir(targetPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == targetPath {
			return nil
		}

		node := Node{
			Name:     d.Name(),
			Children: []Node{},
		}

		if d.IsDir() {
			node.Type = "directory"
		} else {
			node.Type = "file"
			info, err := d.Info()
			if err == nil {
				node.Size = info.Size()
			}
		}

		parentDir := filepath.Dir(path)
		parent, exists := nodeMap[parentDir]
		if !exists {
			return fmt.Errorf("parent directory not found: %s", parentDir)
		}

		parent.Children = append(parent.Children, node)

		if d.IsDir() {
			if len(parent.Children) > 0 {
				nodeMap[path] = &parent.Children[len(parent.Children)-1]
			} else {
				return fmt.Errorf("failed to add directory node: %s", path)
			}
		}

		return nil
	})

	if err != nil {
		return Node{}, fmt.Errorf("failed to walk directory: %w", err)
	}

	return root, nil
}

func (s *TreeStorage) preparePath(userDir, path string) (string, error) {
	if path == "" || path == "/" {
		return userDir, nil
	}

	cleanPath := strings.TrimPrefix(path, "/")

	fullPath := filepath.Join(userDir, cleanPath)

	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("path not found: %s", path)
		}
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("path is not a directory: %s", path)
	}

	return fullPath, nil
}
