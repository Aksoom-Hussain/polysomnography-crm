package commands

import (
	"context"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ImportStudies imports EDF recordings into private storage.
type ImportStudies struct{}

func (*ImportStudies) Name() string        { return "studies:import" }
func (*ImportStudies) Description() string { return "Import EDF recordings into private storage" }

func (*ImportStudies) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FILE", Description: "The EDF files to import", Required: true, Many: true},
	}
}

func (*ImportStudies) Run(ctx context.Context, c *console.Console) error {
	for _, path := range c.Args {
		study, err := actions.ImportStudy(ctx, path, filepath.Base(path))
		if err != nil {
			return err
		}

		if err := model.Create(ctx, &models.AuditLog{Action: "study.import", StudyID: &study.ID}); err != nil {
			return err
		}

		c.Successf("Imported as %s (%s, %.0f s, %d signals).", study.SubjectCode, study.StudyType, study.DurationSeconds, len(study.Signals.V))
	}

	return nil
}
