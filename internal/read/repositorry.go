package read

import (
	"lamdaPractice/internal/db"
)

func repositoryGetUser(id string) (Response, error) {

	conn, err := db.Init()
	if err != nil {
		return Response{}, err
	}

	query := `SELECT id, name, email FROM users WHERE id = $1`

	var u Response
	err = conn.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		return Response{}, err
	}

	return u, nil
}
