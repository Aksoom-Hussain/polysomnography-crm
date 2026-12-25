package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type DeidentifyStudy struct {
	StudyID int64
}

func (DeidentifyStudy) JobOptions() queue.Options {
	return queue.Options{Tries: 2, Backoff: []time.Duration{time.Minute}, Timeout: 30 * time.Minute}
}

func (j DeidentifyStudy) Handle(ctx context.Context) error {
	study, err := model.Find[models.Study](ctx, j.StudyID)
	if err != nil {
		return err
	}

	if err := actions.DeidentifyStudy(ctx, &study); err != nil {
		return err
	}

	return model.Create(ctx, &models.AuditLog{Action: "study.deidentify", StudyID: &study.ID})
}
