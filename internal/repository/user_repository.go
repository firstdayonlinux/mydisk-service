package repository

import (
	"database/sql"
	"fmt"
	"log"
	"mydisk-service/internal/config"
	"mydisk-service/internal/models"
	"os"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) SaveUser(email, password string) (*models.User, error) {
	var user models.User

	if exists, err := r.UserExists(email); err != nil {
		return nil, err
	} else if exists {
		return nil, fmt.Errorf("user already exists")
	}

	sqlString := `
	INSERT INTO users (email, password_hash)
	VALUES ($1, $2)
	RETURNING id, email, "group", password_hash, created_at, updated_at
	`

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := r.db.QueryRow(sqlString, email, password)

	err = row.Scan(&user.ID, &user.Email, &user.Group, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	tx.Commit()

	userID := config.UsersFilesPath + user.ID.String()
	if err := os.MkdirAll(userID, 0755); err != nil {
		log.Println("dir create failed:", err)
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*models.UserResponse, error) {
	var user models.UserResponse

	sqlString := `SELECT id, email, "group", password_hash, created_at  FROM users WHERE email = $1`

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := r.db.QueryRow(sqlString, email)

	err = row.Scan(&user.ID, &user.Email, &user.Group, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}

	tx.Commit()

	return &user, nil
}

func (r *UserRepository) GetUserByID(id uuid.UUID) (*models.UserResponse, error) {
	var user models.UserResponse

	sqlString := `SELECT id, email, "group", password_hash, created_at  FROM users WHERE id = $1`

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := r.db.QueryRow(sqlString, id)

	err = row.Scan(&user.ID, &user.Email, &user.Group, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}

	tx.Commit()

	return &user, nil
}

func (r *UserRepository) UserExists(email string) (bool, error) {
	sqlString := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool

	tx, err := r.db.Begin()
	if err != nil {
		return false, err
	}

	defer tx.Rollback()
	if err := r.db.QueryRow(sqlString, email).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to scan user: %w", err)
	}

	tx.Commit()

	return exists, nil
}
