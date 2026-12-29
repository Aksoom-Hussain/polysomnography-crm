package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// An imported event list is one edit holding every event of its group, like an imported hypnogram.
func addEventsToScoringEditsTable(ctx context.Context) error {
	return schema.Alter(ctx, "scoring_edits", func(table *schema.Blueprint) {
		table.JSONB("events").Nullable()
	})
}
