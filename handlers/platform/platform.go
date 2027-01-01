package platform

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	backup, err := commands.LastBackupBeforeMigrating(r)
	if err != nil {
		return web.Fail(err)
	}
	platform := services.From(r)
	return inertia.Render("Admin/Platform", inertia.Props{
		"registrationOpen": !platform.RegistrationDisabled,
		"jev":              platform.Classifier != nil,
		"lastBackup":       backup,
	})
}
