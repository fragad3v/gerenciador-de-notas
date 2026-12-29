package domain

type User struct {
	ID    string
	Nome  string
	Email string
}

func ValidateUser(user User) bool {
	if user.Nome == "" || user.Email == "" {
		return false
	}
	return false
}
