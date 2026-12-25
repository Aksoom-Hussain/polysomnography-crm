package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type AnalyzeStudy struct {
	StudyID int64
	// Restage re-runs automatic staging; false reuses the stored hypnogram (settings or scoring edits changed).
	Restage bool
}

func (AnalyzeStudy) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: time.Hour}
}

func (j AnalyzeStudy) Handle(ctx context.Context) error {
	study, err := model.Find[models.Study](ctx, j.StudyID)
	if err != nil {
		return err
	}

	if err := actions.AnalyzeStudy(ctx, &study, j.Restage); err != nil {
		return err
	}

	return model.Create(ctx, &models.AuditLog{Action: "study.analyze", StudyID: &study.ID})
}
