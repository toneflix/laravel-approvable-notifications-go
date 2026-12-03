// Package migrations holds the approvable notifications table's migrations.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All are the package's migrations.
var All = []db.Migration{
	{Name: "2024_06_11_172655_create_approvable_notifications_table", Run: createApprovableNotificationsTable},
}

func createApprovableNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "approvable_notifications", func(table *schema.Blueprint) {
		table.ID()
		table.NullableMorphs("notifier")
		table.NullableMorphs("notifiable")
		table.NullableMorphs("actionable")
		table.String("title").Nullable()
		table.String("message").Nullable()
		table.JSON("data").Nullable()
		table.SmallInteger("status").Default(1)
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
	})
}
