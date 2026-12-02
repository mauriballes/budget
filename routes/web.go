package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/spa"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/v1").JSON().Group(func(route *routing.Router) {
		route.Post("/auth/register", api.Register)
		route.Post("/auth/login", api.Login)
		route.Post("/auth/logout", api.Logout)

		route.Middleware(middleware.APIUser{}).Group(func(route *routing.Router) {
			route.Get("/me", api.Me)
			route.Post("/me/password", api.ChangePassword)

			route.Get("/accounts", api.ListAccounts)
			route.Post("/accounts", api.CreateAccount)
			route.Patch("/accounts/{id}", api.UpdateAccount)
			route.Get("/accounts/{id}/transactions", api.ListTransactions)
			route.Post("/accounts/{id}/reconcile", api.Reconcile)
			route.Post("/transactions", api.CreateTransaction)
			route.Post("/transfers", api.CreateTransfer)

			route.Get("/categories", api.ListCategories)
			route.Post("/category-groups", api.CreateGroup)
			route.Patch("/category-groups/{id}", api.RenameGroup)
			route.Post("/categories", api.CreateCategory)
			route.Patch("/categories/{id}", api.UpdateCategory)
			route.Post("/assign", api.Assign)
			route.Post("/cover", api.Cover)
			route.Get("/plan", api.Plan)

			route.Post("/tokens", api.CreateToken)
			route.Get("/tokens", api.ListTokens)
			route.Delete("/tokens/{id}", api.DeleteToken)

			route.Post("/suggest", api.SuggestCategory)
			route.Get("/drafts", api.ListDrafts)
			route.Post("/drafts/{id}/confirm", api.ConfirmDraft)
			route.Delete("/drafts/{id}", api.DeleteDraft)

			route.Middleware(middleware.Admin{}).Group(func(route *routing.Router) {
				route.Get("/admin/users", api.ListUsers)
				route.Post("/admin/users/{id}/approve", api.ApproveUser)
				route.Post("/admin/users/{id}/reject", api.RejectUser)
			})
		})

		route.Fallback(func(*web.Request) *web.Response {
			return api.Error(http.StatusNotFound, "not found")
		})
	})

	route.Fallback(spa.Show)
}
