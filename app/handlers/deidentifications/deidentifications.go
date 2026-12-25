package deidentifications

import (
	"go.laravel.com/auth"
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
	if err := auth.Authorize(r, models.DeidentifyStudy(&study)); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.DeidentifyStudy{StudyID: study.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.deidentify.requested", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "De-identification started. Reload in a minute to download the copy.")

	return web.Back()
}
