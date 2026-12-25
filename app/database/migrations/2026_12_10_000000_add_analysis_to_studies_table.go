package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAnalysisToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.String("analysis_status").Nullable()
		table.Text("analysis_error").Nullable()
		table.JSONB("analysis").Nullable()
		table.Timestamp("analyzed_at").Nullable()
	})
}
