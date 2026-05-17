package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"max-chatbot/internal/model"

	"github.com/jmoiron/sqlx"
)

// QuestRepository defines the contract for quest persistence.
type QuestRepository interface {
	GetAll(ctx context.Context) ([]model.Quest, error)
	GetQuestByID(ctx context.Context, id int) (*model.Quest, error)
	GetQuestionsByQuestID(ctx context.Context, questID int) ([]model.Question, error)
	GetQuestionByID(ctx context.Context, questionID int) (*model.Question, error)
	GetUserProgress(ctx context.Context, userID, questID int) (*model.UserQuestProgress, error)
	SaveUserProgress(ctx context.Context, progress *model.UserQuestProgress) error
}

type questRepo struct {
	db *sqlx.DB
}

// NewQuestRepository creates a new quest repository instance.
func NewQuestRepository(db *sqlx.DB) QuestRepository {
	return &questRepo{db: db}
}

func (r *questRepo) GetAll(ctx context.Context) ([]model.Quest, error) {
	quests := make([]model.Quest, 0)
	query := `SELECT id, title, description, reward_points, created_at FROM quests ORDER BY id`

	err := r.db.SelectContext(ctx, &quests, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get quests: %w", err)
	}

	return quests, nil
}

func (r *questRepo) GetQuestByID(ctx context.Context, id int) (*model.Quest, error) {
	var q model.Quest
	query := `SELECT id, title, description, reward_points, created_at FROM quests WHERE id = $1`

	err := r.db.GetContext(ctx, &q, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("quest with id %d not found: %w", id, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("failed to get quest %d: %w", id, err)
	}

	return &q, nil
}

func (r *questRepo) GetQuestionsByQuestID(ctx context.Context, questID int) ([]model.Question, error) {
	questions := make([]model.Question, 0)
	query := `SELECT id, quest_id, exhibit_id, text, correct_answer, options, created_at FROM questions WHERE quest_id = $1 ORDER BY id`

	err := r.db.SelectContext(ctx, &questions, query, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to get questions for quest %d: %w", questID, err)
	}

	return questions, nil
}

func (r *questRepo) GetQuestionByID(ctx context.Context, questionID int) (*model.Question, error) {
	var q model.Question
	query := `SELECT id, quest_id, exhibit_id, text, correct_answer, options, created_at FROM questions WHERE id = $1`

	err := r.db.GetContext(ctx, &q, query, questionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("question with id %d not found: %w", questionID, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("failed to get question %d: %w", questionID, err)
	}

	return &q, nil
}

func (r *questRepo) GetUserProgress(ctx context.Context, userID, questID int) (*model.UserQuestProgress, error) {
	var p model.UserQuestProgress
	query := `SELECT user_id, quest_id, score, is_completed, completed_at FROM user_quest_progress WHERE user_id = $1 AND quest_id = $2`

	err := r.db.GetContext(ctx, &p, query, userID, questID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Return empty progress if no record exists yet
			return &model.UserQuestProgress{
				UserID:      userID,
				QuestID:     questID,
				Score:       0,
				IsCompleted: false,
			}, nil
		}
		return nil, fmt.Errorf("failed to get user progress: %w", err)
	}

	return &p, nil
}

func (r *questRepo) SaveUserProgress(ctx context.Context, p *model.UserQuestProgress) error {
	query := `
		INSERT INTO user_quest_progress (user_id, quest_id, score, is_completed, completed_at)
		VALUES (:user_id, :quest_id, :score, :is_completed, :completed_at)
		ON CONFLICT (user_id, quest_id) DO UPDATE SET
			score = EXCLUDED.score,
			is_completed = EXCLUDED.is_completed,
			completed_at = EXCLUDED.completed_at
	`
	_, err := r.db.NamedExecContext(ctx, query, p)
	if err != nil {
		return fmt.Errorf("failed to save user progress: %w", err)
	}

	return nil
}
