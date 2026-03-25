package read

import (
	"context"
)

func GetUser(ctx context.Context, id string) (Response, error) {
	return repositoryGetUser(id)
}
