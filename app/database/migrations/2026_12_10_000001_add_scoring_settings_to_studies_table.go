package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addScoringSettingsToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.Double("lights_out_seconds").Nullable()
		table.Double("lights_on_seconds").Nullable()
		table.String("study_type").Default("diagnostic")
		table.Boolean("supplemental_o2").Default(false)
	})
}
