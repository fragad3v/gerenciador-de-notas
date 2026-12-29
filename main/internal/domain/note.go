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

func (n Note) Validate() bool {
	if n.Title == "" || n.Content == "" || n.UserID == "" {
		return false
	}
	return true
}

func (n *Note) Archive() error {
	if n.Archived {
		return ErrNoteAlreadyArchived
	}
	n.Archived = true
	n.UpdatedAt = time.Now()
	return nil
}
