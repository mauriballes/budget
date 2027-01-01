package transactions

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

type NewTransaction struct {
	AccountID  int64  `json:"account_id"`
	CategoryID *int64 `json:"category_id"`
	Amount     int64  `json:"amount"`
	Date       string `json:"date"`
	Payee      string `json:"payee"`
	Memo       string `json:"memo"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewTransaction]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.AddTransaction(r, pages.BudgetID(r), ledger.Transaction{
		AccountID:  form.AccountID,
		CategoryID: form.CategoryID,
		Amount:     form.Amount,
		Date:       form.Date,
		Payee:      form.Payee,
		Memo:       form.Memo,
	}); err != nil {
		return pages.Invalid("amount", err)
	}
	services.Capture(r, "transaction_created", map[string]any{"account_id": form.AccountID, "categorized": form.CategoryID != nil, "is_outflow": form.Amount < 0, "source": "web"})
	pages.Toast(r, "Transaction saved")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[NewTransaction]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.UpdateTransaction(r, pages.BudgetID(r), ledger.Transaction{
		ID:         id,
		AccountID:  form.AccountID,
		CategoryID: form.CategoryID,
		Amount:     form.Amount,
		Date:       form.Date,
		Payee:      form.Payee,
		Memo:       form.Memo,
	}); err != nil {
		return pages.Invalid("amount", err)
	}
	pages.Toast(r, "Transaction updated")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.DeleteTransaction(r, pages.BudgetID(r), id); err != nil {
		return pages.Invalid("amount", err)
	}
	pages.Toast(r, "Transaction deleted")
	return web.Back()
}
