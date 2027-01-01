package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/api"
	"app/handlers/approvals"
	"app/handlers/assignments"
	"app/handlers/budgets"
	"app/handlers/categories"
	"app/handlers/categorygroups"
	"app/handlers/confirmations"
	"app/handlers/covers"
	"app/handlers/currentbudget"
	"app/handlers/drafts"
	"app/handlers/invitations"
	"app/handlers/join"
	"app/handlers/labs"
	"app/handlers/members"
	"app/handlers/passwords"
	"app/handlers/plan"
	"app/handlers/platform"
	"app/handlers/rebalances"
	"app/handlers/reconciliations"
	"app/handlers/reflections"
	"app/handlers/registrations"
	"app/handlers/rejections"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/suspensions"
	"app/handlers/tokens"
	"app/handlers/transactions"
	"app/handlers/transfers"
	"app/handlers/users"
	"app/handlers/yearplanincomes"
	"app/handlers/yearplanitems"
	"app/handlers/yearplans"
	authstore "app/internal/auth"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/v1").JSON().Without(inertia.Middleware{}).Group(func(route *routing.Router) {
		route.Post("/auth/register", api.Register)
		route.Post("/auth/login", api.Login)
		route.Post("/auth/logout", api.Logout)

		route.Middleware(middleware.APIUser{}).Group(func(route *routing.Router) {
			route.Get("/me", api.Me)
		})

		route.Middleware(middleware.APIUser{TokenPermission: authstore.PermissionFull}, middleware.APIEditBudget{}).Group(func(route *routing.Router) {
			route.Get("/accounts", api.ListAccounts)
			route.Post("/accounts", api.CreateAccount)
			route.Patch("/accounts/{id}", api.UpdateAccount)
			route.Get("/accounts/{id}/transactions", api.ListTransactions)
			route.Post("/accounts/{id}/reconcile", api.Reconcile)
			route.Post("/transactions", api.CreateTransaction)
			route.Patch("/transactions/{id}", api.UpdateTransaction)
			route.Delete("/transactions/{id}", api.DeleteTransaction)
			route.Post("/transfers", api.CreateTransfer)

			route.Get("/categories", api.ListCategories)
			route.Post("/category-groups", api.CreateGroup)
			route.Patch("/category-groups/{id}", api.RenameGroup)
			route.Post("/categories", api.CreateCategory)
			route.Patch("/categories/{id}", api.UpdateCategory)
			route.Post("/assign", api.Assign)
			route.Post("/cover", api.Cover)
			route.Get("/plan", api.Plan)

			route.Post("/suggest", api.SuggestCategory)
			route.Get("/drafts", api.ListDrafts)
			route.Post("/drafts/{id}/confirm", api.ConfirmDraft)
			route.Delete("/drafts/{id}", api.DeleteDraft)
		})

		route.Middleware(middleware.APIUser{}, middleware.SessionOnly{}).Group(func(route *routing.Router) {
			route.Post("/me/password", api.ChangePassword)

			route.Middleware(middleware.APIEditBudget{}).Post("/tokens", api.CreateToken)
			route.Get("/tokens", api.ListTokens)
			route.Delete("/tokens/{id}", api.DeleteToken)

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

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Post("/register", registrations.Store)
	})

	route.Get("/join/{token}", join.Show)
	route.Post("/join/{token}", join.Store)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Put("/settings/password", passwords.Update)
		route.Put("/settings/labs", labs.Update)
		route.Post("/budgets", budgets.Store)
		route.Patch("/budgets/{id}", budgets.Update)
		route.Delete("/budgets/{id}", budgets.Destroy)
		route.Post("/budgets/{id}/restore", budgets.Restore)
		route.Put("/current-budget", currentbudget.Update)

		route.Middleware(middleware.WriteToShownBudget{}).Group(func(route *routing.Router) {
			route.Delete("/tokens/{id}", tokens.Destroy)
			route.Post("/invitations", invitations.Store)
			route.Delete("/invitations/{id}", invitations.Destroy)
			route.Patch("/members/{id}", members.Update)
			route.Delete("/members/{id}", members.Destroy)
		})

		route.Middleware(middleware.WriteToShownBudget{}, middleware.EditBudget{}).Group(func(route *routing.Router) {
			route.Get("/", plan.Show).Name("home")
			route.Post("/assignments", assignments.Store)
			route.Post("/covers", covers.Store)

			route.Get("/inbox", drafts.Index)
			route.Get("/inbox/{id}", drafts.Show)
			route.Delete("/inbox/{id}", drafts.Destroy)
			route.Post("/inbox/{id}/confirm", confirmations.Store)

			route.Get("/accounts", accounts.Index)
			route.Post("/accounts", accounts.Store)
			route.Get("/accounts/{id}", accounts.Show)
			route.Patch("/accounts/{id}", accounts.Update)
			route.Post("/accounts/{id}/reconcile", reconciliations.Store)
			route.Post("/transactions", transactions.Store)
			route.Patch("/transactions/{id}", transactions.Update)
			route.Delete("/transactions/{id}", transactions.Destroy)
			route.Post("/transfers", transfers.Store)

			route.Get("/reflect", reflections.Index)
			route.Get("/reflect/categories/{id}", reflections.Show)

			route.Get("/settings", settings.Show)
			route.Post("/category-groups", categorygroups.Store)
			route.Patch("/category-groups/{id}", categorygroups.Update)
			route.Post("/categories", categories.Store)
			route.Patch("/categories/{id}", categories.Update)
			route.Post("/tokens", tokens.Store)
		})

		route.Middleware(middleware.YearPlanLab{}, middleware.WriteToShownBudget{}, middleware.EditBudget{}).Group(func(route *routing.Router) {
			route.Get("/year-plan", yearplans.Show)
			route.Post("/year-plans", yearplans.Store)
			route.Patch("/year-plans/{id}", yearplans.Update)
			route.Delete("/year-plans/{id}", yearplans.Destroy)
			route.Put("/year-plans/{id}/income", yearplanincomes.Update)
			route.Post("/year-plans/{id}/items", yearplanitems.Store)
			route.Patch("/year-plan-items/{id}", yearplanitems.Update)
			route.Delete("/year-plan-items/{id}", yearplanitems.Destroy)
		})

		route.Middleware(middleware.RebalanceLab{}, middleware.WriteToShownBudget{}, middleware.EditBudget{}).Group(func(route *routing.Router) {
			route.Get("/rebalance", rebalances.Show)
			route.Post("/rebalance", rebalances.Store)
		})

		route.Middleware(users.AdminOnly{}).Group(func(route *routing.Router) {
			route.Get("/admin", users.Index)
			route.Post("/admin/users/{id}/approve", approvals.Store)
			route.Post("/admin/users/{id}/reject", rejections.Store)
			route.Post("/admin/users/{id}/suspend", suspensions.Store)
			route.Delete("/admin/users/{id}/suspend", suspensions.Destroy)
			route.Get("/admin/platform", platform.Show)
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
