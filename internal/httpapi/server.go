package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/jev"
	"github.com/mauriballes/budget/internal/ledger"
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
	mux.HandleFunc("POST /v1/me/password", s.requireUser(s.changePassword))
	mux.HandleFunc("GET /v1/admin/users", s.requireAdmin(s.adminUsers))
	mux.HandleFunc("POST /v1/admin/users/{id}/approve", s.requireAdmin(s.adminApprove))
	mux.HandleFunc("POST /v1/admin/users/{id}/reject", s.requireAdmin(s.adminReject))

	mux.HandleFunc("GET /v1/accounts", s.requireUser(s.listAccounts))
	mux.HandleFunc("POST /v1/accounts", s.requireUser(s.createAccount))
	mux.HandleFunc("PATCH /v1/accounts/{id}", s.requireUser(s.updateAccount))
	mux.HandleFunc("GET /v1/accounts/{id}/transactions", s.requireUser(s.listTxns))
	mux.HandleFunc("POST /v1/accounts/{id}/reconcile", s.requireUser(s.reconcile))
	mux.HandleFunc("POST /v1/transactions", s.requireUser(s.createTxn))
	mux.HandleFunc("POST /v1/transfers", s.requireUser(s.transfer))

	mux.HandleFunc("GET /v1/categories", s.requireUser(s.listCategories))
	mux.HandleFunc("POST /v1/category-groups", s.requireUser(s.createGroup))
	mux.HandleFunc("PATCH /v1/category-groups/{id}", s.requireUser(s.renameGroup))
	mux.HandleFunc("POST /v1/categories", s.requireUser(s.createCategory))
	mux.HandleFunc("PATCH /v1/categories/{id}", s.requireUser(s.updateCategory))
	mux.HandleFunc("POST /v1/assign", s.requireUser(s.assign))
	mux.HandleFunc("POST /v1/cover", s.requireUser(s.cover))
	mux.HandleFunc("GET /v1/plan", s.requireUser(s.plan))

	mux.HandleFunc("POST /v1/tokens", s.requireUser(s.createToken))
	mux.HandleFunc("GET /v1/tokens", s.requireUser(s.listTokens))
	mux.HandleFunc("DELETE /v1/tokens/{id}", s.requireUser(s.deleteToken))

	mux.HandleFunc("POST /v1/notes", s.requireAgent(s.createNote))
	mux.HandleFunc("POST /mcp", s.requireAgent(s.mcp))
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("POST /v1/suggest", s.requireUser(s.suggestCategory))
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
