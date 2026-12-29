package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Consent is taken on paper before a recording is made, so the app no longer tracks it.
func dropResearchConsentFromStudiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.DropColumn("research_consent")
	})
}
