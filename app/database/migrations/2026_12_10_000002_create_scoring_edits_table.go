package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Manual scoring changes are kept as an append-only history (AASM III.A.5, III.D.1): the effective
// score is the automatic one with every edit applied in order, and each edit names its scorer.
func createScoringEditsTable(ctx context.Context) error {
	return schema.Create(ctx, "scoring_edits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_id").References("studies").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("kind")
		table.Integer("epoch").Nullable()
		table.String("stage").Nullable()
		table.JSONB("event").Nullable()
		table.Timestamp("created_at")

		table.Index("study_id", "id")
	})
}
