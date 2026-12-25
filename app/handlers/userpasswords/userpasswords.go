package userpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Password string `json:"password"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, rule.Min(models.MinPassword), hash.Password))
}

// Update sets a new password for someone who is locked out; the changed hash signs them out everywhere.
func Update(r *web.Request) *web.Response {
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
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}
	if err := actions.AuditUser(r, "user.password.reset", &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password reset. Ask them to change it on their profile.")

	return web.Back()
}
