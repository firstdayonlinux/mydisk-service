package service

import (
	"database/sql"
	"errors"
	"fmt"
	"mydisk-service/internal/models"
	"mydisk-service/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) RegisterUser(req models.RegisterRequest) (*models.User, error) {
	exists, err := s.userRepo.UserExists(req.Email)
	if err != nil {
		return nil, err
	} else if exists {
		return nil, fmt.Errorf("user already exists")
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}

	user, err := s.userRepo.SaveUser(req.Email, string(passHash))
	if err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

func (s *AuthService) LoginUser(req models.LoginRequest) (*models.UserResponse, error) {
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err == sql.ErrNoRows {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return &models.UserResponse{
		ID:           user.ID,
		Email:        user.Email,
		Group:        user.Group,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
	}, nil
}

func (s *AuthService) ChangePassword(userID uuid.UUID, oldPassword, newPassword string) error {
	hash, err := s.userRepo.GetPasswordHash(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(oldPassword)); err != nil {
		return err
	}

	newHashPass, err := bcrypt.GenerateFromPassword([]byte(newPassword), 10)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePassword(userID, string(newHashPass)); err != nil {
		return err
	}
	return nil
}
