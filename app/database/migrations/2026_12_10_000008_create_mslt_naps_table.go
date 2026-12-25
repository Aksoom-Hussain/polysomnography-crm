package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMSLTNapsTable(ctx context.Context) error {
	return schema.Create(ctx, "mslt_naps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_id").References("studies").CascadeOnDelete()
		table.ForeignID("entered_by").Nullable().References("users").NullOnDelete()
		table.Integer("nap")
		table.String("lights_out").Nullable()
		table.String("lights_on").Nullable()
		table.Double("sleep_latency_min").Nullable()
		table.Double("rem_latency_min").Nullable()
		table.Double("tst_min").Nullable()
		table.Double("n1_min").Nullable()
		table.Double("n2_min").Nullable()
		table.Double("n3_min").Nullable()
		table.Double("rem_min").Nullable()
		table.Timestamps()

		table.Unique("study_id", "nap")
	})
}
