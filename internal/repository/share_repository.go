package repository

import (
	"database/sql"
	"fmt"
	"mydisk-service/internal/models"

	"github.com/google/uuid"
)

type ShareRepository struct {
	db *sql.DB
}

func NewShareRepository(db *sql.DB) *ShareRepository {
	return &ShareRepository{db: db}
}

func (r *ShareRepository) CreateShare(sharereq *models.Share) (*models.Share, error) {
	var share models.Share

	sqlString := `
	INSERT INTO file_shares (file_id, token, expires_at, is_active)
	VALUES ($1, $2, $3, $4)
	RETURNING id, file_id, token, created_at, expires_at, is_active
	`
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := r.db.QueryRow(sqlString, sharereq.FileID, sharereq.Token, sharereq.ExpiresAt, sharereq.IsActive)

	err = row.Scan(&share.ID, &share.FileID, &share.Token, &share.CreatedAt, &share.ExpiresAt, &share.IsActive)
	if err != nil {
		return nil, fmt.Errorf("failed to scan share: %w", err)
	}

	tx.Commit()

	return &share, nil
}

func (r *ShareRepository) GetShareByToken(token string) (*models.Share, error) {
	var share models.Share

	sqlString := `
	SELECT * FROM file_shares
	WHERE token = $1
	`

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	err = r.db.QueryRow(sqlString, token).Scan(
		&share.ID,
		&share.FileID,
		&share.Token,
		&share.CreatedAt,
		&share.ExpiresAt,
		&share.IsActive,
	)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get share by token: %w", err)
	}

	tx.Commit()

	return &share, nil
}

func (r *ShareRepository) GetSharesByFileID(fileID uuid.UUID) ([]models.Share, error) {
	var shares []models.Share

	sqlString := `
        SELECT id, file_id, token, created_at, expires_at, is_active
        FROM file_shares
        WHERE file_id = $1
        ORDER BY created_at DESC
    `

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := r.db.Query(sqlString, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shares by file_id: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var share models.Share
		err := rows.Scan(
			&share.ID,
			&share.FileID,
			&share.Token,
			&share.CreatedAt,
			&share.ExpiresAt,
			&share.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan share row: %w", err)
		}
		shares = append(shares, share)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate share rows: %w", err)
	}

	tx.Commit()

	return shares, nil
}

func (r *ShareRepository) DeleteShare(token string) error {
	sqlString := `DELETE FROM file_shares WHERE token = $1`

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := r.db.Exec(sqlString, token)
	if err != nil {
		return fmt.Errorf("failed to delete share: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	tx.Commit()

	return nil
}
