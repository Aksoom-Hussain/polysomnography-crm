package auditlogs

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewAuditLog()); err != nil {
		return web.Fail(err)
	}

	logs, err := model.Query[models.AuditLog]().With("user", "study", "target_user").OrderByDesc("id").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("AuditLogs/Index", inertia.Props{"logs": logs})
}
