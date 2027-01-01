package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_02_000000_adopt_budget_schema", Run: adoptBudgetSchema},
	{Name: "2026_12_02_000001_add_web_sessions", Run: addWebSessions},
	{Name: "2026_12_26_000000_add_token_permissions", Run: addTokenPermissions},
	{Name: "2026_12_26_000001_add_category_targets", Run: addCategoryTargets},
	{Name: "2026_12_29_000001_add_category_due_days", Run: addCategoryDueDays},
	{Name: "2026_12_30_000001_add_category_goals", Run: addCategoryGoals},
	{Name: "2026_12_31_000001_add_budgets", Run: addBudgets},
	{Name: "2026_12_31_000002_add_budget_sharing", Run: addBudgetSharing},
	{Name: "2026_12_31_000003_add_budget_trash", Run: addBudgetTrash},
	{Name: "2027_01_01_000001_add_year_plans", Run: addYearPlans},
	{Name: "2027_01_01_000002_add_labs_rebalance", Run: addLabsRebalance},
}
