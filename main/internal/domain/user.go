package domain

type User struct {
	ID    string
	Name  string
	Email string
}

func (u User) Validate() bool {
	if u.Name == "" || u.Email == "" {
		return false
	}
	return true
}
