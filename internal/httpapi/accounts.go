package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"app/internal/auth"
	"app/internal/ledger"
)

func (s *Server) listAccounts(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	accts, err := ledger.ListAccounts(ctx, u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, accts)
}

func (s *Server) createAccount(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	var body struct {
		Name            string `json:"name"`
		Type            string `json:"type"`
		Currency        string `json:"currency"`
		StartingBalance int64  `json:"starting_balance"`
		Date            string `json:"date"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	a, err := ledger.CreateAccount(ctx, u.ID, body.Name, body.Type, body.Currency, body.StartingBalance, body.Date)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) updateAccount(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		Closed *bool `json:"closed"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if body.Closed == nil {
		writeErr(w, fmt.Errorf("closed is required"))
		return
	}
	a, err := ledger.SetAccountClosed(ctx, u.ID, id, *body.Closed)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) listTxns(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	txns, err := ledger.ListTransactions(ctx, u.ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, txns)
}

func (s *Server) reconcile(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		Balance int64  `json:"balance"`
		Date    string `json:"date"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := ledger.Reconcile(ctx, u.ID, id, body.Balance, body.Date); err != nil {
		writeErr(w, err)
		return
	}
	a, err := ledger.GetAccount(ctx, u.ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) createTxn(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	var body struct {
		AccountID  int64  `json:"account_id"`
		CategoryID *int64 `json:"category_id"`
		Amount     int64  `json:"amount"`
		Date       string `json:"date"`
		Payee      string `json:"payee"`
		Memo       string `json:"memo"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	t, err := ledger.AddTransaction(ctx, u.ID, ledger.Transaction{
		AccountID:  body.AccountID,
		CategoryID: body.CategoryID,
		Amount:     body.Amount,
		Date:       body.Date,
		Payee:      body.Payee,
		Memo:       body.Memo,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) transfer(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	var body struct {
		FromAccountID int64  `json:"from_account_id"`
		ToAccountID   int64  `json:"to_account_id"`
		Amount        int64  `json:"amount"`
		Date          string `json:"date"`
		Memo          string `json:"memo"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := ledger.Transfer(ctx, u.ID, body.FromAccountID, body.ToAccountID, body.Amount, body.Date, body.Memo); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"ok": "true"})
}
