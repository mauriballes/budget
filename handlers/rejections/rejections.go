package rejections

import (
	"go.laravel.com/web"

	"app/handlers/users"
)

func Store(r *web.Request) *web.Response {
	return users.SetStatus(r, "rejected", "Rejected")
}
