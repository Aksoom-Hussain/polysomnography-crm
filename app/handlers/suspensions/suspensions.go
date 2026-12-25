package suspensions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return change(r, new(date.Now(r)), "user.suspended", "Account suspended. They can no longer sign in.")
}

func Destroy(r *web.Request) *web.Response {
	return change(r, nil, "user.restored", "Account restored.")
}

func change(r *web.Request, at *time.Time, action, toast string) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ChangeAccess(&user)); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &user, db.Values{"suspended_at": at}); err != nil {
		return web.Fail(err)
	}
	if err := actions.AuditUser(r, action, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", toast)

	return web.Back()
}
