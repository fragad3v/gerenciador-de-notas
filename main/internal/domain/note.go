package domain

import (
	"time"
)

type Note struct {
	ID        string
	UserID    string
	Title     string
	Content   string
	Archived  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ValidateNote(note Note) bool {
	if note.Title == "" || note.Content == "" || note.UserID == "" {
		return false
	}
	return true
}
