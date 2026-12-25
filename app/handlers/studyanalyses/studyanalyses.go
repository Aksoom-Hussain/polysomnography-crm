package studyanalyses

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.AnalyzeStudy(&study)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &study, db.Values{"analysis_status": "queued", "analysis_error": nil}); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.AnalyzeStudy{StudyID: study.ID, Restage: true}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.analyze.requested", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Analysis started. It takes about a minute per recording.")

	return web.Back()
}
