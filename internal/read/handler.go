package read

import (
	"context"

	"lamdaPractice/internal/graphql"
)

type Response struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func Handler(ctx context.Context, event graphql.AppSyncEvent) (Response, error) {

	id := event.Arguments["id"].(string)

	user, err := GetUser(ctx, id)
	if err != nil {
		return Response{}, err
	}
	return user, nil
}
