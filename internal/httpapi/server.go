package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/jev"
	"github.com/mauriballes/budget/internal/ledger"
	"github.com/mauriballes/budget/internal/notes"
	"github.com/mauriballes/budget/internal/static"
)

type Server struct {
	Auth       *auth.Store
	Ledger     *ledger.Store
	Classifier jev.Classifier
	Secret     string
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /v1/auth/register", s.register)
	mux.HandleFunc("POST /v1/auth/login", s.login)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	mux.HandleFunc("GET /v1/me", s.requireUser(s.me))
	mux.HandleFunc("GET /v1/admin/users", s.requireAdmin(s.adminUsers))
	mux.HandleFunc("POST /v1/admin/users/{id}/approve", s.requireAdmin(s.adminApprove))
	mux.HandleFunc("POST /v1/admin/users/{id}/reject", s.requireAdmin(s.adminReject))

	mux.HandleFunc("GET /v1/accounts", s.requireUser(s.listAccounts))
	mux.HandleFunc("POST /v1/accounts", s.requireUser(s.createAccount))
	mux.HandleFunc("GET /v1/accounts/{id}/transactions", s.requireUser(s.listTxns))
	mux.HandleFunc("POST /v1/accounts/{id}/reconcile", s.requireUser(s.reconcile))
	mux.HandleFunc("POST /v1/transactions", s.requireUser(s.createTxn))
	mux.HandleFunc("POST /v1/transfers", s.requireUser(s.transfer))

	mux.HandleFunc("GET /v1/categories", s.requireUser(s.listCategories))
	mux.HandleFunc("POST /v1/category-groups", s.requireUser(s.createGroup))
	mux.HandleFunc("POST /v1/categories", s.requireUser(s.createCategory))
	mux.HandleFunc("POST /v1/assign", s.requireUser(s.assign))
	mux.HandleFunc("GET /v1/plan", s.requireUser(s.plan))

	mux.HandleFunc("POST /v1/tokens", s.requireUser(s.createToken))
	mux.HandleFunc("GET /v1/tokens", s.requireUser(s.listTokens))
	mux.HandleFunc("DELETE /v1/tokens/{id}", s.requireUser(s.deleteToken))

	mux.HandleFunc("POST /v1/notes", s.requireAgent(s.createNote))
	mux.HandleFunc("GET /v1/drafts", s.requireUser(s.listDrafts))
	mux.HandleFunc("POST /v1/drafts/{id}/confirm", s.requireUser(s.confirmDraft))
	mux.HandleFunc("DELETE /v1/drafts/{id}", s.requireUser(s.deleteDraft))

	dist, err := fs.Sub(static.Dist, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/" {
			if _, err := fs.Stat(dist, strings.TrimPrefix(r.URL.Path, "/")); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrNotFound), errors.Is(err, ledger.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case errors.Is(err, auth.ErrUnauthorized), errors.Is(err, auth.ErrInvalidLogin):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
	case errors.Is(err, auth.ErrForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
	case errors.Is(err, auth.ErrPending):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "pending approval"})
	case errors.Is(err, auth.ErrRejected):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "rejected"})
	case errors.Is(err, auth.ErrEmailTaken):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email taken"})
	case errors.Is(err, ledger.ErrConflict):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "conflict"})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}

func (s *Server) setSession(w http.ResponseWriter, id string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    id,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) userFromRequest(r *http.Request) (*auth.User, error) {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return s.Auth.UserForToken(strings.TrimPrefix(h, "Bearer "))
	}
	c, err := r.Cookie("session")
	if err != nil {
		return nil, auth.ErrUnauthorized
	}
	return s.Auth.UserForSession(c.Value)
}

type handler func(w http.ResponseWriter, r *http.Request, u *auth.User)

func (s *Server) requireUser(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.userFromRequest(r)
		if err != nil {
			writeErr(w, err)
			return
		}
		h(w, r, u)
	}
}

func (s *Server) requireAdmin(h handler) http.HandlerFunc {
	return s.requireUser(func(w http.ResponseWriter, r *http.Request, u *auth.User) {
		if !u.IsAdmin {
			writeErr(w, auth.ErrForbidden)
			return
		}
		h(w, r, u)
	})
}

func (s *Server) requireAgent(next handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hdr := r.Header.Get("Authorization")
		if !strings.HasPrefix(hdr, "Bearer ") {
			writeErr(w, auth.ErrUnauthorized)
			return
		}
		u, err := s.Auth.UserForToken(strings.TrimPrefix(hdr, "Bearer "))
		if err != nil {
			writeErr(w, err)
			return
		}
		next(w, r, u)
	}
}

func userJSON(u *auth.User) map[string]any {
	return map[string]any{
		"id":       u.ID,
		"email":    u.Email,
		"status":   u.Status,
		"is_admin": u.IsAdmin,
	}
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	u, err := s.Auth.Register(body.Email, body.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, userJSON(u))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	u, err := s.Auth.Authenticate(body.Email, body.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	id, exp, err := s.Auth.CreateSession(u.ID, 30*24*time.Hour)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.setSession(w, id, exp)
	writeJSON(w, http.StatusOK, userJSON(u))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		_ = s.Auth.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, u *auth.User) {
	writeJSON(w, http.StatusOK, userJSON(u))
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request, u *auth.User) {
	users, err := s.Auth.ListUsers()
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(users))
	for i := range users {
		out = append(out, userJSON(&users[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) adminApprove(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.Auth.SetStatus(id, "active"); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "active"})
}

func (s *Server) adminReject(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.Auth.SetStatus(id, "rejected"); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

func (s *Server) listAccounts(w http.ResponseWriter, r *http.Request, u *auth.User) {
	accts, err := s.Ledger.ListAccounts(u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, accts)
}

func (s *Server) createAccount(w http.ResponseWriter, r *http.Request, u *auth.User) {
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
	a, err := s.Ledger.CreateAccount(u.ID, body.Name, body.Type, body.Currency, body.StartingBalance, body.Date)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) listTxns(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	txns, err := s.Ledger.ListTransactions(u.ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, txns)
}

func (s *Server) reconcile(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		Balance int64  `json:"balance"`
		Date    string `json:"date"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Ledger.Reconcile(u.ID, id, body.Balance, body.Date); err != nil {
		writeErr(w, err)
		return
	}
	a, err := s.Ledger.GetAccount(u.ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) createTxn(w http.ResponseWriter, r *http.Request, u *auth.User) {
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
	t, err := s.Ledger.AddTransaction(u.ID, ledger.Transaction{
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
	if err := s.Ledger.Transfer(u.ID, body.FromAccountID, body.ToAccountID, body.Amount, body.Date, body.Memo); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"ok": "true"})
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request, u *auth.User) {
	cats, err := s.Ledger.ListCategories(u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cats)
}

func (s *Server) createGroup(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	g, err := s.Ledger.CreateGroup(u.ID, body.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) createCategory(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		GroupID  int64  `json:"group_id"`
		Name     string `json:"name"`
		Currency string `json:"currency"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	c, err := s.Ledger.CreateCategory(u.ID, body.GroupID, body.Name, body.Currency)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) assign(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		CategoryID int64  `json:"category_id"`
		Month      string `json:"month"`
		Amount     int64  `json:"amount"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Ledger.Assign(u.ID, body.CategoryID, body.Month, body.Amount); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) plan(w http.ResponseWriter, r *http.Request, u *auth.User) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(time.FixedZone("America/La_Paz", -4*3600)).Format("2006-01")
	}
	p, err := s.Ledger.Plan(u.ID, month)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) createToken(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if body.Name == "" {
		body.Name = "agent"
	}
	plain, prefix, err := s.Auth.CreateToken(u.ID, body.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"token": plain, "prefix": prefix, "name": body.Name})
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request, u *auth.User) {
	toks, err := s.Auth.ListTokens(u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toks)
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.Auth.DeleteToken(u.ID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createNote(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Text       string  `json:"text"`
		AccountID  *int64  `json:"account_id"`
		Currency   *string `json:"currency"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	amount, cur, perr := notes.Parse(body.Text, body.Currency)
	if cur == nil && body.AccountID != nil {
		if a, err := s.Ledger.GetAccount(u.ID, *body.AccountID); err == nil {
			c := a.Currency
			cur = &c
			if perr != nil && *perr == "could not detect currency" {
				perr = nil
			}
		}
	}
	var suggested *int64
	if s.Classifier != nil && perr == nil {
		cats, err := s.Ledger.ListCategories(u.ID)
		if err == nil && len(cats) > 0 {
			criteria := map[string]string{}
			byName := map[string]int64{}
			for _, c := range cats {
				if cur != nil && c.Currency != *cur {
					continue
				}
				label := fmt.Sprintf("%s (%s)", c.Name, c.Currency)
				criteria[label] = c.Name + " expenses in " + c.Currency
				byName[label] = c.ID
				byName[c.Name] = c.ID
			}
			if len(criteria) > 0 {
				if choice, err := s.Classifier.Classify(body.Text, criteria); err == nil {
					if id, ok := byName[choice]; ok {
						suggested = &id
					}
				}
			}
		}
	}
	d, err := s.Ledger.InsertDraft(u.ID, body.Text, amount, cur, body.AccountID, suggested, perr)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) listDrafts(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ds, err := s.Ledger.ListDrafts(u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}

func (s *Server) confirmDraft(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		AccountID            int64  `json:"account_id"`
		CategoryID           int64  `json:"category_id"`
		Amount               int64  `json:"amount"`
		Date                 string `json:"date"`
		Payee                string `json:"payee"`
		Memo                 string `json:"memo"`
		CoverFromCategoryID  *int64 `json:"cover_from_category_id"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	res, err := s.Ledger.ConfirmDraft(u.ID, id, body.AccountID, body.CategoryID, body.Amount, body.Date, body.Payee, body.Memo, body.CoverFromCategoryID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteDraft(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.Ledger.DeleteDraft(u.ID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
