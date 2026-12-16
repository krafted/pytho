package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("username").Unique()
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password").Nullable()
		table.RememberToken()
		table.String("profile_photo_path").Nullable()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		table.Timestamps()

		table.Unique("provider", "provider_id")
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
