package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBodyMeasurementsToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.Double("height_cm").Nullable()
		table.Double("weight_kg").Nullable()
	})
}
