package studyexports

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show downloads the de-identified recording; raw files never leave the system.
func Show(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ExportStudy(&study)); err != nil {
		return web.Fail(err)
	}

	if err := actions.Audit(r, "study.export", &study); err != nil {
		return web.Fail(err)
	}

	return web.Download(actions.StoragePath(r, *study.DeidentifiedPath), study.SubjectCode+".edf").
		WithHeader("X-Content-SHA256", *study.DeidentifiedSha256)
}
