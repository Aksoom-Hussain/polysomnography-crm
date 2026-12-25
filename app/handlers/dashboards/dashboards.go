package dashboards

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	dashboard, err := actions.BuildDashboard(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"dashboard": dashboard}

	if auth.Authorize(r, models.ViewAuditLog()) == nil {
		activity, err := model.Query[models.AuditLog]().
			With("user", "study", "target_user").
			OrderByDesc("id").
			Limit(8).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["activity"] = activity
	}

	return inertia.Render("Dashboard", props)
}
