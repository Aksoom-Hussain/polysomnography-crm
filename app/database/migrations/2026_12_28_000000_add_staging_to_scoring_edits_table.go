package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// An imported hypnogram is one edit holding the whole night, so the history stays readable.
func addStagingToScoringEditsTable(ctx context.Context) error {
	return schema.Alter(ctx, "scoring_edits", func(table *schema.Blueprint) {
		table.JSONB("staging").Nullable()
	})
}
