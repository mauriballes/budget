package suspensions

import (
	"go.laravel.com/web"

	"app/handlers/users"
)

func Store(r *web.Request) *web.Response {
	return users.SetStatus(r, "suspended", "Suspended")
}

func Destroy(r *web.Request) *web.Response {
	return users.SetStatus(r, "active", "Restored")
}
