package domain

type User struct {
	ID    string
	Name  string
	Email string
}

func (u User) Validate() error {
	if u.Name == "" {
		return ErrEmptyName
	}

	if u.Email == "" {
		return ErrEmptyEmail
	}

	return nil
}
