package main

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/bootstrap"
	"app/commands"
	"app/services"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "serve-migrated" {
		app, err := laravel.New(bootstrap.Options())
		if err == nil {
			ctx, c := app.Context(context.Background()), console.New(nil, os.Stdout, os.Stderr)
			if err = commands.BackUpBeforeMigrating(ctx, c); err == nil {
				err = app.Call(ctx, c, "migrate", "--force")
			}
			app.Close()
		}
		if err != nil {
			console.New(nil, os.Stdout, os.Stderr).Error(err.Error())
			os.Exit(1)
		}
		os.Args = os.Args[:1]
	}
	defer services.ClosePostHog()
	laravel.Run(bootstrap.Options())
}
