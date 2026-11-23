package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/notes"
)

func (s *Server) createNote(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Text      string  `json:"text"`
		AccountID *int64  `json:"account_id"`
		Currency  *string `json:"currency"`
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
				if c.Hidden || (cur != nil && c.Currency != *cur) {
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
		AccountID           int64  `json:"account_id"`
		CategoryID          int64  `json:"category_id"`
		Amount              int64  `json:"amount"`
		Date                string `json:"date"`
		Payee               string `json:"payee"`
		Memo                string `json:"memo"`
		CoverFromCategoryID *int64 `json:"cover_from_category_id"`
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
