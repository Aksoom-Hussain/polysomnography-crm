package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudiesTable(ctx context.Context) error {
	return schema.Create(ctx, "studies", func(table *schema.Blueprint) {
		table.ID()
		table.String("subject_code").Unique()
		table.Text("patient_name")
		table.Text("patient_code")
		table.Text("birthdate")
		table.Text("sex")
		table.Text("recorded_on")
		table.Text("original_filename")
		table.String("raw_path")
		table.String("deidentified_path").Nullable()
		table.String("deidentified_sha256").Nullable()
		table.Timestamp("deidentified_at").Nullable()
		table.Boolean("research_consent").Default(false)
		table.Double("duration_seconds")
		table.JSONB("signals")
		table.ForeignID("imported_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
