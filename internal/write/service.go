package write

import (
	"context"
)

func CreateUser(ctx context.Context, name, email string) (interface{}, error) {
	return repositoryCreateUser(name, email)
}
