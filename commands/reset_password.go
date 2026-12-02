package commands

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/internal/auth"
)

type ResetPassword struct{}

func (*ResetPassword) Name() string { return "reset-password" }

func (*ResetPassword) Description() string {
	return "Set a user's password from the first line of stdin and sign out their sessions"
}

func (*ResetPassword) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The user's email", Required: true}}
}

func (*ResetPassword) Run(ctx context.Context, c *console.Console) error {
	c.Info("New password (at least 8 characters), then Enter:")
	in := c.Input
	if in == nil {
		in = os.Stdin
	}
	if err := ResetPasswordFrom(ctx, c.Args[0], in); err != nil {
		return err
	}
	c.Success("Password updated; existing sessions signed out.")
	return nil
}

func ResetPasswordFrom(ctx context.Context, email string, in io.Reader) error {
	u, err := auth.ByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("no user %q: %w", email, err)
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	return auth.SetPassword(ctx, u.ID, strings.TrimRight(line, "\r\n"))
}
