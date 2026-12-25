package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// ActiveUsers keeps suspended accounts out: they cannot sign in, and an open session ends on its next request.
type ActiveUsers struct {
	auth.ModelUsers[User]
}

func (ActiveUsers) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereNull("suspended_at").Find(ctx, id)

	return auth.Found(&user, err)
}

func (ActiveUsers) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereNull("suspended_at").Where("email", "=", email).First(ctx)

	return auth.Found(&user, err)
}
