package httpapi

import (
	"net/http"
	"strconv"

	"github.com/mauriballes/budget/internal/auth"
)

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

func (s *Server) cover(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		FromCategoryID int64  `json:"from_category_id"`
		ToCategoryID   int64  `json:"to_category_id"`
		Month          string `json:"month"`
		Amount         int64  `json:"amount"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Ledger.Cover(u.ID, body.FromCategoryID, body.ToCategoryID, body.Month, body.Amount); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) renameGroup(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	g, err := s.Ledger.RenameGroup(u.ID, id, body.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) updateCategory(w http.ResponseWriter, r *http.Request, u *auth.User) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body struct {
		GroupID int64  `json:"group_id"`
		Name    string `json:"name"`
		Hidden  *bool  `json:"hidden"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	// A body with only "hidden" hides or unhides; anything else renames/moves as before.
	if body.Hidden == nil || body.Name != "" || body.GroupID != 0 {
		if _, err := s.Ledger.UpdateCategory(u.ID, id, body.GroupID, body.Name); err != nil {
			writeErr(w, err)
			return
		}
	}
	if body.Hidden != nil {
		if err := s.Ledger.SetCategoryHidden(u.ID, id, *body.Hidden); err != nil {
			writeErr(w, err)
			return
		}
	}
	c, err := s.Ledger.GetCategory(u.ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
