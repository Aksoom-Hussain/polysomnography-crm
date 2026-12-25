package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAISummariesTable(ctx context.Context) error {
	return schema.Create(ctx, "ai_summaries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("patient_id").Nullable().References("patients").CascadeOnDelete()
		table.String("group_by").Nullable()
		table.String("scope")
		table.ForeignID("requested_by").Nullable().References("users").NullOnDelete()
		table.String("status")
		table.Text("error").Nullable()
		table.String("model")
		table.JSONB("facts")
		table.Text("overview").Nullable()
		table.JSONB("key_measures").Nullable()
		table.Integer("removed").Default(0)
		table.Timestamps()

		table.Index("patient_id", "scope")
		table.Index("group_by", "scope")
	})
}
