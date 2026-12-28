package studystagings

import (
	"context"
	"fmt"
	"os"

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
	"app/support/hypnogram"
)

type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Max(10240)))
}

// Store replaces the night's staging with a manual hypnogram scored in other software. The file itself is not kept:
// it can name the patient, and the stages are all the analysis needs.
func Store(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditScoring(&study)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	data, err := os.ReadFile(form.File.Path())
	if err != nil {
		return web.Fail(err)
	}
	start, _ := study.RecordingStart()
	staging, err := hypnogram.Parse(data, hypnogram.Night{Start: start, Seconds: study.DurationSeconds})
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		payload := db.NewJSON(models.ImportedStaging{Format: staging.Format, Stages: staging.Stages})
		edit := models.ScoringEdit{
			StudyID: study.ID, UserID: &models.CurrentUser(r).ID, Kind: models.EditImport, Staging: &payload, CreatedAt: date.Now(ctx),
		}
		if err := model.Create(ctx, &edit); err != nil {
			return err
		}

		return model.Update(ctx, &study, db.Values{"analysis_status": "queued", "analysis_error": nil})
	})
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.AnalyzeStudy{StudyID: study.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.staging.imported", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Staging imported for %d of %d epochs. Recalculating the results now.", staging.Scored(), len(staging.Stages)))

	return web.Back()
}
