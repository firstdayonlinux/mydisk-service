package repository

import (
	"database/sql"
	"fmt"
	"mydisk-service/internal/models"

	"github.com/google/uuid"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) GetFileByID(fileID uuid.UUID) (*models.File, error) {
	query := `
        SELECT id, user_id, name, path, size, created_at, updated_at
        FROM files
        WHERE id = $1
    `

	var file models.File

	err := r.db.QueryRow(query, fileID).Scan(
		&file.ID,
		&file.UserID,
		&file.Name,
		&file.Path,
		&file.Size,
		&file.CreatedAt,
		&file.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file by id: %w", err)
	}

	return &file, nil
}

func (r *FileRepository) GetFilesByUserID(userID uuid.UUID) ([]models.File, error) {
	query := `
        SELECT id, user_id, name, path, size, created_at, updated_at
        FROM files
        WHERE user_id = $1
        ORDER BY created_at DESC
    `

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by user_id: %w", err)
	}
	defer rows.Close()

	var files []models.File

	for rows.Next() {
		var file models.File
		err := rows.Scan(
			&file.ID,
			&file.UserID,
			&file.Name,
			&file.Path,
			&file.Size,
			&file.CreatedAt,
			&file.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}
		files = append(files, file)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate file rows: %w", err)
	}

	return files, nil
}

func (r *FileRepository) CreateFile(file *models.File) (*models.File, error) {
	query := `
        INSERT INTO files (id, user_id, name, path, size)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, user_id, name, path, size, created_at, updated_at
    `

	if file.ID == uuid.Nil {
		file.ID = uuid.New()
	}

	var createdFile models.File

	err := r.db.QueryRow(
		query,
		file.ID,
		file.UserID,
		file.Name,
		file.Path,
		file.Size,
	).Scan(
		&createdFile.ID,
		&createdFile.UserID,
		&createdFile.Name,
		&createdFile.Path,
		&createdFile.Size,
		&createdFile.CreatedAt,
		&createdFile.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	return &createdFile, nil
}
