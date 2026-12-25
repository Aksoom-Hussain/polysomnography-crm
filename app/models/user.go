package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	Role            Role       `json:"role" db:",default"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

type Role string

const (
	Admin      Role = "admin"
	Clinician  Role = "clinician"
	Researcher Role = "researcher"
)

var Roles = []Role{Admin, Clinician, Researcher}

// SeesIdentity reports whether the user's role works with identified
// patient data; researchers only ever see de-identified studies...
func (u *User) SeesIdentity() bool {
	return u.Role == Admin || u.Role == Clinician
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin)
	}
}

func ViewAuditLog() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin)
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
