package models

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Users struct{}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("id", id).WhereEq("status", "active").First(ctx)
	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereRaw("email = ? COLLATE NOCASE", strings.TrimSpace(email)).First(ctx)
	return auth.Found(&user, err)
}

func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	if _, err := model.Query[User]().WhereEq("id", user.ID).Update(ctx, db.Values{"password_hash": hash}); err != nil {
		return err
	}
	user.Password = hash
	return nil
}

func (Users) UpdateRememberToken(ctx context.Context, user *User, token string) error {
	if _, err := model.Query[User]().WhereEq("id", user.ID).Update(ctx, db.Values{"remember_token": token}); err != nil {
		return err
	}
	user.RememberToken = &token
	return nil
}
