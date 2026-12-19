package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
	"app/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	_, err = services.From(ctx).Accounts.CreateOrg(ctx, user.ID, "Test organisation")

	return err
}
