package studysignals

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/edf"
)

type Window struct {
	Channel int     `json:"channel"`
	From    float64 `json:"from"`
	Seconds float64 `json:"seconds"`
	Points  int     `json:"points"`
}

func Show(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewStudy(&study)); err != nil {
		return web.Fail(err)
	}

	q, err := r.Query[Window]()
	if err != nil {
		return web.Fail(err)
	}

	path := actions.StoragePath(r, study.FileFor(models.CurrentUser(r)))
	window, err := edf.ReadWindow(path, q.Channel, q.From, min(max(q.Seconds, 1), 3600), min(max(q.Points, 100), 4000))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(window)
}
