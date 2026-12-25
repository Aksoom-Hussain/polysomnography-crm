package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// Local demo accounts, one per role; each password is "password"...
func database(ctx context.Context) error {
	for _, account := range []struct {
		name, email string
		role        models.Role
	}{
		{"Super Manager", "admin@example.com", models.Admin},
		{"Sleep Clinician", "clinician@example.com", models.Clinician},
		{"Researcher", "researcher@example.com", models.Researcher},
	} {
		_, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name = account.name
			user.Email = account.email
			user.Role = account.role
		})
		if err != nil {
			return err
		}
	}

	return nil
}
