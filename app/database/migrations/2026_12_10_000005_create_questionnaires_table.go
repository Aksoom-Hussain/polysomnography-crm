package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQuestionnairesTable(ctx context.Context) error {
	return schema.Create(ctx, "questionnaires", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_id").References("studies").CascadeOnDelete()
		table.ForeignID("entered_by").Nullable().References("users").NullOnDelete()
		table.String("instrument")
		table.String("language")
		table.String("administered_on")
		table.JSONB("items")
		table.Integer("total")
		table.Timestamps()

		table.Unique("study_id", "instrument")
	})
}
