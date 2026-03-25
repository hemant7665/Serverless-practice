package write

import (
	"context"

	"lamdaPractice/internal/graphql"
)

func Handler(ctx context.Context, event graphql.AppSyncEvent) (interface{}, error) {
	name := event.Arguments["name"].(string)
	email := event.Arguments["email"].(string)

	return CreateUser(ctx, name, email)
}
