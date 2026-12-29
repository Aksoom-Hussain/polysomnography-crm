package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Studies imported on Windows held backslashes, which a Linux container cannot open.
func useForwardSlashesInStudyPaths(ctx context.Context) error {
	_, err := db.Exec(ctx, `update studies set raw_path = replace(raw_path, '\', '/'), deidentified_path = replace(deidentified_path, '\', '/')`)

	return err
}
