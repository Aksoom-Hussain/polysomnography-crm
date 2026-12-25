package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNeckCircumferenceToStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.Double("neck_cm").Nullable()
	})
}
