package domain

type User struct {
	id    string
	name  string
	email string
}

func (u User) Validate() error {

	if u.id == "" {
		return ErrEmptyUserIdentity
	}

	if u.name == "" {
		return ErrEmptyName
	}

	if u.email == "" {
		return ErrEmptyEmail
	}

	return nil
}

func NewUser(id, name, email string) (*User, error) {
	user := &User{
		id:    id,
		name:  name,
		email: email,
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	return user, nil
}

func (u User) ID() string {
	return u.id
}
func (u User) Name() string {
	return u.name
}

func (u User) Email() string {
	return u.email
}
