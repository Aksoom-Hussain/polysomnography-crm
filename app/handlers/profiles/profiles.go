package profiles

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Form leaves out email and role: those decide who can sign in and see what, so an administrator changes them.
type Form struct {
	Name       string  `json:"name"`
	JobTitle   *string `json:"job_title"`
	Department *string `json:"department"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.Department, rule.Max(255)),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	activity, err := model.Query[models.AuditLog]().
		With("study", "target_user").
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Limit(15).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile/Show", inertia.Props{
		"user":        user,
		"permissions": models.Permissions(r),
		"activity":    activity,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{
		"name": form.Name, "job_title": form.JobTitle, "department": form.Department,
	}); err != nil {
		return web.Fail(err)
	}
	if err := actions.AuditUser(r, "profile.updated", user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile saved.")

	return web.Back()
}
