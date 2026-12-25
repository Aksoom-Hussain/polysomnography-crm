package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBiomarkersToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.JSONB("biomarkers").Nullable()
	})
}
