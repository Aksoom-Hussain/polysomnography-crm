package scoringedits

import (
	"context"
	"fmt"
	"math"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

// Changes is one save from the scoring editor: any number of epoch stages, added and deleted events,
// or a reset that discards every earlier edit.
type Changes struct {
	Epochs []EpochChange `json:"epochs"`
	Add    []Event       `json:"add"`
	Delete []Event       `json:"delete"`
	Reset  bool          `json:"reset"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Epochs, rule.Max(5000)),
		rule.Field(&f.Add, rule.Max(2000)),
		rule.Field(&f.Delete, rule.Max(2000)),
	)
}

type EpochChange struct {
	Epoch int    `json:"epoch"`
	Stage string `json:"stage"`
}

func (f *EpochChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Epoch, rule.Min(0)),
		rule.Field(&f.Stage, rule.Required, rule.In(models.Stages...)),
	)
}

type Event struct {
	Type     string   `json:"type"`
	Start    float64  `json:"start"`
	Duration float64  `json:"duration"`
	Drop     *float64 `json:"drop"`
}

func (f *Event) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.EditableEvents...)),
		rule.Field(&f.Start, rule.Min(0)),
		rule.Field(&f.Duration, rule.Required, rule.Between(0.5, 600)),
		rule.Field(&f.Drop, rule.Between(0, 50)),
	)
}

func Store(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditScoring(&study)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	epochs := int(math.Ceil(study.DurationSeconds / 30))
	for i, e := range form.Epochs {
		if e.Epoch >= epochs {
			return web.Invalid(fmt.Sprintf("epochs.%d.epoch", i), "That epoch is past the end of the recording.")
		}
	}
	for i, e := range append(append([]Event{}, form.Add...), form.Delete...) {
		if e.Start+e.Duration > study.DurationSeconds+1 {
			return web.Invalid(fmt.Sprintf("events.%d", i), "That event runs past the end of the recording.")
		}
	}
	if !form.Reset && len(form.Epochs)+len(form.Add)+len(form.Delete) == 0 {
		return web.Invalid("epochs", "There are no changes to save.")
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		edit := func(kind string, fill func(*models.ScoringEdit)) error {
			e := models.ScoringEdit{StudyID: study.ID, UserID: &user.ID, Kind: kind, CreatedAt: now}
			fill(&e)
			return model.Create(ctx, &e)
		}
		if form.Reset {
			if err := edit(models.EditReset, func(*models.ScoringEdit) {}); err != nil {
				return err
			}
		}
		for _, c := range form.Epochs {
			if err := edit(models.EditEpoch, func(e *models.ScoringEdit) { e.Epoch, e.Stage = new(c.Epoch), new(c.Stage) }); err != nil {
				return err
			}
		}
		for _, batch := range []struct {
			kind   string
			events []Event
		}{{models.EditDelete, form.Delete}, {models.EditAdd, form.Add}} {
			for _, ev := range batch.events {
				payload := db.NewJSON(models.ScoringEvent{Type: ev.Type, Start: ev.Start, Duration: ev.Duration, Drop: ev.Drop})
				if err := edit(batch.kind, func(e *models.ScoringEdit) { e.Event = &payload }); err != nil {
					return err
				}
			}
		}

		return model.Update(ctx, &study, db.Values{"analysis_status": "queued", "analysis_error": nil})
	})
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.AnalyzeStudy{StudyID: study.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.scoring.edited", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Scoring changes saved. Recalculating the indices now.")

	return web.Back()
}
