package model

import "time"

// User represents an authenticated user of the mini app.
type User struct {
	ID           int       `db:"id" json:"id"`
	MaxID        string    `db:"max_id" json:"max_id"`
	// Pointer type because the username may not be provided (NULL in DB)
	Username     *string   `db:"username" json:"username,omitempty"`
	// Pointer type because the language code is optional
	LanguageCode *string   `db:"language_code" json:"language_code,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}
