package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(string(models.Admin), string(models.Clinician), string(models.Researcher))),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users, "roles": models.Roles})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: models.Role(form.Role), Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "user.create", nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User created.")

	return web.Back()
}
