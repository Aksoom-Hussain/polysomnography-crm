package studystagings

import (
	"context"
	"fmt"
	"os"
	"strings"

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
	Files []*web.Upload `json:"files"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Files, rule.Required, rule.Max(5), rule.Each(rule.Max(10240))))
}

// Store replaces the night's staging, or the events of a group, with scoring from other software. The files are not
// kept: they can name the patient, and the stages and events are all the analysis needs.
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
	start, _ := study.RecordingStart()
	night := hypnogram.Night{Start: start, Seconds: study.DurationSeconds}
	var (
		edits []models.ScoringEdit
		done  []string
		seen  = map[string]bool{}
	)
	for _, file := range form.Files {
		data, err := os.ReadFile(file.Path())
		if err != nil {
			return web.Fail(err)
		}
		edit, group, summary, err := read(data, night)
		if err != nil {
			return web.Invalid("files", file.Name+": "+err.Error())
		}
		if seen[group] {
			return web.Invalid("files", "Two of these files hold the same kind of scoring. Choose one of each.")
		}
		seen[group] = true
		edits, done = append(edits, edit), append(done, summary)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for i := range edits {
			edits[i].StudyID, edits[i].UserID, edits[i].CreatedAt = study.ID, &models.CurrentUser(r).ID, date.Now(ctx)
			if err := model.Create(ctx, &edits[i]); err != nil {
				return err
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
	if err := actions.Audit(r, "study.staging.imported", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Imported "+strings.Join(done, "; ")+". Recalculating the results now.")

	return web.Back()
}

// read turns one file into the edit that applies it, the group of scoring it replaces, and a line for the user.
func read(data []byte, night hypnogram.Night) (edit models.ScoringEdit, group, summary string, err error) {
	if !hypnogram.IsEventList(data) {
		staging, err := hypnogram.Parse(data, night)
		if err != nil {
			return edit, "", "", err
		}
		payload := db.NewJSON(models.ImportedStaging{Format: staging.Format, Stages: staging.Stages})

		return models.ScoringEdit{Kind: models.EditImport, Staging: &payload}, "staging",
			fmt.Sprintf("staging for %d of %d epochs", staging.Scored(), len(staging.Stages)), nil
	}

	list, err := hypnogram.ParseEvents(data, night)
	if err != nil {
		return edit, "", "", err
	}
	events := make([]models.ScoringEvent, len(list.Events))
	for i, e := range list.Events {
		events[i] = models.ScoringEvent{Type: e.Type, Start: e.Start, Duration: e.Duration}
	}
	payload := db.NewJSON(models.ImportedEvents{Group: list.Group, Events: events})
	summary = fmt.Sprintf("%d %s events", len(events), list.Group)
	if n := list.Skipped + list.Outside; n > 0 {
		summary += fmt.Sprintf(" (%d left out: not used in the indices, or outside the recording)", n)
	}

	return models.ScoringEdit{Kind: models.EditImportEvents, Events: &payload}, list.Group, summary, nil
}
