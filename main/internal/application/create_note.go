package application

import (
	"fmt"

	"github.com/fragad3v/Gerenciador-de-Notas/internal/domain"
	"github.com/google/uuid"
)

func CreateNote(title, content, userID string) (*domain.Note, error) {
	id, err := uuid.NewRandom()

	if err != nil {
		return nil, fmt.Errorf("generate note ID: %w", err)
	}

	return domain.NewNote(
		id.String(),
		title,
		content,
		userID,
	)
}
