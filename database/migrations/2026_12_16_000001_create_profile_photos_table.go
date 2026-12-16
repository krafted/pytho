package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Profile photos live in the database because Vercel's filesystem is
// read-only and doesn't persist between instances...
func createProfilePhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "profile_photos", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Primary().Constrained().CascadeOnDelete()
		table.String("content_type")
		table.Binary("contents")
		table.Timestamps()
	})
}
