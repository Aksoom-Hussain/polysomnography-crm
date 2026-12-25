package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileToUsersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("job_title").Nullable()
		table.String("department").Nullable()
		table.Timestamp("suspended_at").Nullable()
	})
	if err != nil {
		return err
	}

	// Account changes name the account they were made to; users are suspended, never deleted.
	return schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ForeignID("target_user_id").Nullable().References("users")
	})
}
