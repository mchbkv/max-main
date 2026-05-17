package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"max-chatbot/internal/model"

	"github.com/jmoiron/sqlx"
)

// ExhibitRepository defines the contract for exhibit persistence.
type ExhibitRepository interface {
	GetAll(ctx context.Context, limit, offset int) ([]model.Exhibit, error)
	GetByID(ctx context.Context, id int) (*model.Exhibit, error)
	Upsert(ctx context.Context, exhibit *model.Exhibit) error
}

type exhibitRepo struct {
	db *sqlx.DB
}

// NewExhibitRepository creates a new exhibit repository instance.
func NewExhibitRepository(db *sqlx.DB) ExhibitRepository {
	return &exhibitRepo{db: db}
}

// GetAll returns a paginated list of exhibits.
func (r *exhibitRepo) GetAll(ctx context.Context, limit, offset int) ([]model.Exhibit, error) {
	// Initialize an empty slice so the JSON response is [] instead of null when there are no rows
	exhibits := make([]model.Exhibit, 0)

	query := `SELECT id, title, description, image_url, location FROM exhibits ORDER BY id LIMIT $1 OFFSET $2`

	err := r.db.SelectContext(ctx, &exhibits, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get exhibits (limit: %d, offset: %d): %w", limit, offset, err)
	}

	return exhibits, nil
}

// GetByID returns a single exhibit by its primary key.
func (r *exhibitRepo) GetByID(ctx context.Context, id int) (*model.Exhibit, error) {
	var exhibit model.Exhibit
	query := `SELECT id, title, description, image_url, location FROM exhibits WHERE id = $1`

	err := r.db.GetContext(ctx, &exhibit, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("exhibit with id %d not found: %w", id, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("failed to get exhibit by id: %w", err)
	}

	return &exhibit, nil
}

// Upsert inserts a new exhibit or updates an existing one (matched by title).
func (r *exhibitRepo) Upsert(ctx context.Context, exhibit *model.Exhibit) error {
	var existingID int
	queryCheck := `SELECT id FROM exhibits WHERE title = $1`
	err := r.db.GetContext(ctx, &existingID, queryCheck, exhibit.Title)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Not found, insert a new row
			queryInsert := `
				INSERT INTO exhibits (title, description, image_url, location) 
				VALUES ($1, $2, $3, $4) RETURNING id`
			err = r.db.QueryRowContext(ctx, queryInsert, exhibit.Title, exhibit.Description, exhibit.ImageURL, exhibit.Location).Scan(&exhibit.ID)
			if err != nil {
				return fmt.Errorf("failed to insert exhibit: %w", err)
			}
			return nil
		}
		return fmt.Errorf("failed to check exhibit existence: %w", err)
	}

	// Found, update existing row
	exhibit.ID = existingID
	queryUpdate := `
		UPDATE exhibits 
		SET description = $1, image_url = $2, location = $3
		WHERE id = $4`
	_, err = r.db.ExecContext(ctx, queryUpdate, exhibit.Description, exhibit.ImageURL, exhibit.Location, exhibit.ID)
	if err != nil {
		return fmt.Errorf("failed to update exhibit: %w", err)
	}

	return nil
}
