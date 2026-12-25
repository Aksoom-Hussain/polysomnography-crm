package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("study_id").Nullable().References("studies").NullOnDelete()
		table.String("action")
		table.String("ip").Nullable()
		table.Timestamp("created_at")

		table.Index("study_id", "created_at")
	})
	if err != nil {
		return err
	}

	// The audit trail is append-only: the database itself refuses edits and deletes...
	_, err = db.Unprepared(ctx, `
		create function audit_logs_append_only() returns trigger as $$
		begin
			raise exception 'audit_logs is append-only';
		end;
		$$ language plpgsql;

		create trigger audit_logs_append_only
			before update or delete or truncate on audit_logs
			for each statement execute function audit_logs_append_only();
	`)

	return err
}
