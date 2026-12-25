package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudyAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "study_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_id").References("studies").CascadeOnDelete()
		table.ForeignID("uploaded_by").Nullable().References("users").NullOnDelete()
		table.String("kind")
		table.Text("original_name")
		table.String("path")
		table.String("content_type")
		table.BigInteger("size")
		table.Timestamp("created_at")

		table.Index("study_id", "id")
	})
}
