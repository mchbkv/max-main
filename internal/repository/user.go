package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"max-chatbot/internal/model"

	"github.com/jmoiron/sqlx"
)

// UserRepository defines the contract for user persistence.
type UserRepository interface {
	GetByMaxID(ctx context.Context, maxID string) (*model.User, error)
	GetByID(ctx context.Context, id int) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
}

type userRepo struct {
	db *sqlx.DB
}

// NewUserRepository creates a new user repository instance.
func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepo{db: db}
}

// GetByMaxID returns a user by their unique MAX messenger ID.
func (r *userRepo) GetByMaxID(ctx context.Context, maxID string) (*model.User, error) {
	var user model.User
	query := `SELECT id, max_id, username, language_code, created_at FROM users WHERE max_id = $1`

	err := r.db.GetContext(ctx, &user, query, maxID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user with max_id %s not found: %w", maxID, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("failed to get user by max_id: %w", err)
	}

	return &user, nil
}

func (r *userRepo) GetByID(ctx context.Context, id int) (*model.User, error) {
	var user model.User
	query := `SELECT id, max_id, username, language_code, created_at FROM users WHERE id = $1`

	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user with id %d not found: %w", id, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return &user, nil
}

// Create inserts a new user and populates the struct with DB-generated fields (id, created_at).
func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (max_id, username, language_code) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, user.MaxID, user.Username, user.LanguageCode).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}
