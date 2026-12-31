package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/mcp"
	"app/middleware"
)

func Agents(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.AgentToken{}).Group(func(route *routing.Router) {
		route.Middleware(middleware.APIEditBudget{}).Post("/v1/notes", api.CreateNote)
		route.Post("/mcp", mcp.Store)
	})
	route.Match([]string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions}, "/mcp", func(*web.Request) *web.Response {
		return web.NoContent().WithStatus(http.StatusMethodNotAllowed).WithHeader("Allow", "POST")
	})
}
