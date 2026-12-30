package application

import (
	"fmt"

	"github.com/fragad3v/Gerenciador-de-Notas/internal/domain"
	"github.com/google/uuid"
)

func CreateUser(name, email string) (*domain.User, error) {
	id, err := uuid.NewRandom()

	if err != nil {
		return nil, fmt.Errorf("generate user ID: %w", err)
	}

	return domain.NewUser(
		id.String(),
		name,
		email,
	)
}
