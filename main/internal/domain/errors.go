package domain

import "errors"

var ErrNoteAlreadyArchived = errors.New(
	"note is already archived",
)
