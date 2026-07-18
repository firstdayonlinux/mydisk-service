package storage

import (
	"encoding/json"
	"fmt"
	"log"
	"mydisk-service/internal/config"
	"mydisk-service/internal/models"
	"os"
	"sync"

	"github.com/google/uuid"
)

type Storage struct {
	filePath string
	mtx      sync.RWMutex
}

type UsersData struct {
	Users []models.User `json:"users"`
}

func NewStorage(filePath string) *Storage {
	return &Storage{
		filePath: filePath,
		mtx:      sync.RWMutex{},
	}
}

func (s *Storage) SaveUser(user models.User) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	var data UsersData
	if err := s.readFile(&data); err != nil {
		return err
	}
	if user.ID == uuid.Nil {
		return fmt.Errorf("id must be not nil")
	}

	for _, existUser := range data.Users {
		if user.Email == existUser.Email {
			return fmt.Errorf("user with this email already created")
		}
	}

	data.Users = append(data.Users, user)

	userID := config.UsersFilesPath + user.ID.String()
	if err := os.MkdirAll(userID, 0755); err != nil {
		log.Println("dir create failed:", err)
		return err
	}

	return s.writeFile(data)
}

func (s *Storage) GetAllUsers() ([]models.User, error) {
	s.mtx.RLock()
	defer s.mtx.Unlock()

	var data UsersData
	if err := s.readFile(&data); err != nil {
		return nil, err
	}

	return data.Users, nil
}

// func (s *Storage) GetUserByID(id uuid.UUID) (models.User, error) {
// 	s.mtx.RLock()
// 	defer s.mtx.RUnlock()

// 	var data UsersData
// 	if err := s.readFile(&data); err != nil {
// 		return models.User{}, err
// 	}

// 	for _, user := range data.Users {
// 		if user.ID == id {
// 			return user, nil
// 		}
// 	}

// 	return models.User{}, fmt.Errorf("user not found")
// }

func (s *Storage) readFile(data interface{}) error {
	file, err := os.OpenFile(s.filePath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}
	if stat.Size() == 0 {
		return nil
	}

	decoder := json.NewDecoder(file)
	return decoder.Decode(data)
}

func (s *Storage) writeFile(data interface{}) error {
	file, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(data)
}
