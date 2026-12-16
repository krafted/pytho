package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPensTable(ctx context.Context) error {
	err := schema.Create(ctx, "pens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("slug").Unique()
		table.String("title").Nullable()
		table.Text("content")
		table.Text("description").Nullable()
		table.String("visibility").Default("public")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("pen_id").Constrained().CascadeOnDelete()
		table.Text("body")
		table.JSON("properties").Nullable()
		table.Timestamps()
	})
}
