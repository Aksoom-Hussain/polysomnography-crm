package users

import (
	"time"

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

var roleRule = rule.In(string(models.Admin), string(models.Clinician), string(models.Researcher))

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
		rule.Field(&f.Role, rule.Required, roleRule),
		rule.Field(&f.Password, rule.Required, rule.Min(models.MinPassword), hash.Password),
	)
}

type Account struct {
	Name       string  `json:"name"`
	Email      string  `json:"email" transform:"lowercase"`
	Role       string  `json:"role"`
	JobTitle   *string `json:"job_title"`
	Department *string `json:"department"`
}

func (f *Account) Rules(r *web.Request) (validation.Rules, error) {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(user)),
		rule.Field(&f.Role, rule.Required, roleRule),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.Department, rule.Max(255)),
	), nil
}

type row struct {
	models.User
	LastLogin *time.Time `json:"last_login"`
}

type login struct {
	UserID int64
	At     time.Time
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	logins, err := db.Select[login](r, "select user_id, max(created_at) as at from audit_logs where action = 'login' and user_id is not null group by user_id")
	if err != nil {
		return web.Fail(err)
	}
	lastLogin := map[int64]*time.Time{}
	for _, l := range logins {
		lastLogin[l.UserID] = &l.At
	}
	rows := make([]row, len(users))
	for i, u := range users {
		rows[i] = row{User: u, LastLogin: lastLogin[u.ID]}
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users": rows, "roles": models.Roles, "permissions": models.Permissions(r),
	})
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
	if err := actions.AuditUser(r, "user.create", &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User created.")

	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{
		"user":            user,
		"roles":           models.Roles,
		"permissions":     models.Permissions(r),
		"canChangeAccess": auth.Authorize(r, models.ChangeAccess(&user)) == nil,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Account]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role(form.Role)
	action := "user.updated"
	if role != user.Role {
		if err := auth.Authorize(r, models.ChangeAccess(&user)); err != nil {
			return web.Fail(err)
		}
		action = "user.role." + form.Role
	}
	if err := model.Update(r, &user, db.Values{
		"name": form.Name, "email": form.Email, "role": role, "job_title": form.JobTitle, "department": form.Department,
	}); err != nil {
		return web.Fail(err)
	}
	if err := actions.AuditUser(r, action, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User saved.")

	return web.Back()
}
