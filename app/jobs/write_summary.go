package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type WriteSummary struct {
	SummaryID int64
}

func (WriteSummary) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 16 * time.Minute}
}

func (j WriteSummary) Handle(ctx context.Context) error {
	summary, err := model.Find[models.AISummary](ctx, j.SummaryID)
	if err != nil {
		return err
	}

	return actions.WriteSummary(ctx, &summary)
}
