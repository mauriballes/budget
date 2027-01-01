package commands

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/console"

	"app/internal/auth"
	"app/services"
)

type SetUpAdmin struct{}

func (*SetUpAdmin) Name() string { return "set-up-admin" }

func (*SetUpAdmin) Description() string {
	return "Create or reactivate the ADMIN_EMAIL account with the password from the first line of stdin"
}

func (*SetUpAdmin) Run(ctx context.Context, c *console.Console) error {
	email := services.From(ctx).AdminEmail
	if email == "" {
		return fmt.Errorf("set ADMIN_EMAIL to the admin's email")
	}
	c.Info("Password for " + email + " (at least 8 characters), then Enter:")
	password, err := readPassword(input(c))
	if err != nil {
		return err
	}
	u, err := auth.Register(ctx, email, password)
	if errors.Is(err, auth.ErrEmailTaken) {
		if u, err = auth.ByEmail(ctx, email); err == nil {
			err = auth.SetPassword(ctx, u.ID, password)
		}
	}
	if err != nil {
		return err
	}
	if err := auth.SetStatus(ctx, u.ID, "active"); err != nil {
		return err
	}
	c.Success(u.Email + " can sign in as the admin.")
	return nil
}
