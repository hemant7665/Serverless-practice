package write

import (
	"lamdaPractice/internal/db"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func repositoryCreateUser(name, email string) (User, error) {

	conn, err := db.Init()
	if err != nil {
		return User{}, err
	}

	query := `
		INSERT INTO users(name, email)
		VALUES($1, $2)
		RETURNING id, name, email
	`

	var u User
	err = conn.QueryRow(query, name, email).
		Scan(&u.ID, &u.Name, &u.Email)

	if err != nil {
		return User{}, err
	}

	return u, nil
}
