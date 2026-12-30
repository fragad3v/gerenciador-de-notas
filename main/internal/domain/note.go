package domain

import (
	"time"
)

type Note struct {
	id        string
	userID    string
	title     string
	content   string
	archived  bool
	createdAt time.Time
	updatedAt time.Time
}

func (n Note) Validate() error { //Guard Clauses
	if n.title == "" {
		return ErrEmptyTitle
	}

	if n.content == "" {
		return ErrEmptyContent
	}

	if n.userID == "" {
		return ErrEmptyUserID
	}

	if n.id == "" {
		return ErrEmptyNoteID
	}

	return nil
}

func (n *Note) Archive() error {
	if n.archived {
		return ErrNoteAlreadyArchived
	}
	n.archived = true
	n.updatedAt = time.Now()
	return nil
}

func NewNote(id, title, content, userID string) (*Note, error) {
	now := time.Now()

	note := &Note{
		id:        id,
		title:     title,
		content:   content,
		userID:    userID,
		archived:  false,
		createdAt: now,
		updatedAt: now,
	}

	err := note.Validate()
	if err != nil {
		return nil, err
	}

	return note, nil
}

func (n Note) Title() string {
	return n.title
}

func (n Note) UserID() string {
	return n.userID
}

func (n Note) ID() string {
	return n.id
}

func (n Note) Content() string {
	return n.content
}

func (n Note) IsArchived() bool {
	return n.archived
}

func (n Note) CreatedAt() time.Time {
	return n.createdAt
}

func (n Note) UpdatedAt() time.Time {
	return n.updatedAt
}

func (n *Note) ChangeTitle(title string) error {
	if title == "" {
		return ErrEmptyTitle
	}
	n.updatedAt = time.Now()
	n.title = title
	return nil
}

func (n *Note) ChangeContent(content string) error {
	if content == "" {
		return ErrEmptyContent
	}
	n.updatedAt = time.Now()
	n.content = content
	return nil
}
