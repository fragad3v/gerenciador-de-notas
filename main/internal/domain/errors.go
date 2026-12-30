package domain

import "errors"

var (
	ErrNoteAlreadyArchived = errors.New("note is already archived")
	ErrEmptyTitle          = errors.New("note title cannot be empty")
	ErrEmptyContent        = errors.New("note content cannot be empty")
	ErrEmptyUserID         = errors.New("note user ID cannot be empty")
	ErrEmptyName           = errors.New("user name cannot be empty")
	ErrEmptyEmail          = errors.New("user email cannot be empty")
	ErrEmptyNoteID         = errors.New("note ID cannot be empty")
	ErrEmptyUserIdentity   = errors.New("user ID cannot be empty")
)
