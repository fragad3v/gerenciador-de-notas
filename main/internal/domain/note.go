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

func (n Note) Validate() error {
	if n.Title == "" {
		return ErrEmptyTitle
	}

	if n.Content == "" {
		return ErrEmptyContent
	}

	if n.UserID == "" {
		return ErrEmptyUserID
	}

	return nil
}

func (n *Note) Archive() error {
	if n.Archived {
		return ErrNoteAlreadyArchived
	}
	n.Archived = true
	n.UpdatedAt = time.Now()
	return nil
}
