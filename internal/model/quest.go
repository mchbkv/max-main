package model

import (
	"encoding/json"
	"time"
)

// Quest represents a quiz/quest available to users.
type Quest struct {
	ID           int       `db:"id" json:"id"`
	Title        string    `db:"title" json:"title"`
	Description  *string   `db:"description" json:"description,omitempty"`
	RewardPoints int       `db:"reward_points" json:"reward_points"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// Question represents a single question within a quest.
type Question struct {
	ID            int             `db:"id" json:"id"`
	QuestID       int             `db:"quest_id" json:"quest_id"`
	ExhibitID     *int            `db:"exhibit_id" json:"exhibit_id,omitempty"`
	Text          string          `db:"text" json:"text"`
	CorrectAnswer string          `db:"correct_answer" json:"-"` // Hidden from the frontend response
	OptionsJSON   json.RawMessage `db:"options" json:"options"`  // JSONB stored as raw JSON
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
}

// UserQuestProgress tracks a user's progress within a specific quest.
type UserQuestProgress struct {
	UserID      int        `db:"user_id" json:"user_id"`
	QuestID     int        `db:"quest_id" json:"quest_id"`
	Score       int        `db:"score" json:"score"`
	IsCompleted bool       `db:"is_completed" json:"is_completed"`
	CompletedAt *time.Time `db:"completed_at" json:"completed_at,omitempty"`
}

// AnswerRequest is the request body sent by the client when answering a question.
type AnswerRequest struct {
	Answer string `json:"answer"`
}

// AnswerResponse is the result returned after checking an answer.
type AnswerResponse struct {
	Correct       bool `json:"correct"`
	PointsAwarded int  `json:"points_awarded"`
	TotalScore    int  `json:"total_score"`
	QuestComplete bool `json:"quest_complete"`
}
