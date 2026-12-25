package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A daytime MSLT or MWT recording points at the overnight PSG it follows.
func addOvernightStudyToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.ForeignID("overnight_study_id").Nullable().References("studies").NullOnDelete()
	})
}
