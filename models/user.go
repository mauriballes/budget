package models

import (
	"context"

	"go.laravel.com/auth"
)

type User struct {
	ID            int64   `json:"id"`
	Email         string  `json:"email"`
	Password      string  `json:"-" db:"password_hash"`
	RememberToken *string `json:"-"`
	Status        string  `json:"status"`
	IsAdmin       bool    `json:"is_admin"`
	CreatedAt     string  `json:"-"`
	LabsYearPlan  bool    `json:"-"`
	LabsRebalance bool    `json:"-"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
