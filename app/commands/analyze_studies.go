package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// AnalyzeStudies scores studies in the foreground, for batches and for
// recordings imported from the command line.
type AnalyzeStudies struct{}

func (*AnalyzeStudies) Name() string        { return "studies:analyze" }
func (*AnalyzeStudies) Description() string { return "Run sleep staging and event scoring on studies" }

func (*AnalyzeStudies) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "SUBJECT", Description: "Subject codes to analyze (all studies when omitted)", Many: true},
	}
}

func (*AnalyzeStudies) Run(ctx context.Context, c *console.Console) error {
	query := model.Query[models.Study]().OrderBy("id")
	if len(c.Args) > 0 {
		query = query.WhereIn("subject_code", c.Args)
	}

	studies, err := query.Get(ctx)
	if err != nil {
		return err
	}

	for _, study := range studies {
		c.Infof("Analyzing %s...", study.SubjectCode)
		if err := actions.AnalyzeStudy(ctx, &study, true); err != nil {
			c.Errorf("%s: %v", study.SubjectCode, err)
			continue
		}
		if err := model.Create(ctx, &models.AuditLog{Action: "study.analyze", StudyID: &study.ID}); err != nil {
			return err
		}
		c.Successf("Analyzed %s.", study.SubjectCode)
	}

	return nil
}
