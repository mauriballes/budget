package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/ledger"
	"github.com/mauriballes/budget/internal/money"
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
	res, err := s.addNote(u.ID, body.Text, body.AccountID, body.Currency)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) addNote(userID int64, text string, accountID *int64, currency *string) (*noteResponse, error) {
	amount, cur, perr := notes.Parse(text, currency)
	if cur == nil && accountID != nil {
		if a, err := s.Ledger.GetAccount(userID, *accountID); err == nil {
			c := a.Currency
			cur = &c
			if perr != nil && *perr == "could not detect currency" {
				perr = nil
			}
		}
	}
	var suggested *int64
	if strings.TrimSpace(text) != "" {
		suggested = s.suggest(userID, text, cur)
	}
	if cur == nil && suggested != nil {
		if c, err := s.Ledger.GetCategory(userID, *suggested); err == nil {
			cc := c.Currency
			cur = &cc
			if perr != nil && *perr == "could not detect currency" {
				perr = nil
			}
		}
	}
	d, err := s.Ledger.InsertDraft(userID, text, amount, cur, accountID, suggested, perr)
	if err != nil {
		return nil, err
	}
	return &noteResponse{Draft: d, Category: s.noteCategory(userID, d)}, nil
}

type noteResponse struct {
	*ledger.Draft
	Category *noteCategory `json:"category"`
}

type noteCategory struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Currency       string `json:"currency"`
	Month          string `json:"month"`
	Available      int64  `json:"available"`
	AvailableAfter *int64 `json:"available_after"`
	Empty          bool   `json:"empty"`
	ReadyToAssign  int64  `json:"ready_to_assign"`
	Notice         string `json:"notice"`
}

func (s *Server) noteCategory(userID int64, d *ledger.Draft) *noteCategory {
	if d.SuggestedCategoryID == nil {
		return nil
	}
	c, err := s.Ledger.GetCategory(userID, *d.SuggestedCategoryID)
	if err != nil {
		return nil
	}
	month := time.Now().In(laPazTZ()).Format("2006-01")
	avail, err := s.Ledger.CategoryAvailable(userID, c.ID, month)
	if err != nil {
		return nil
	}
	rta, err := s.Ledger.ReadyToAssign(userID, c.Currency)
	if err != nil {
		return nil
	}
	nc := &noteCategory{ID: c.ID, Name: c.Name, Currency: c.Currency, Month: month, Available: avail, ReadyToAssign: rta}
	left := avail
	if d.Amount != nil {
		after := avail - *d.Amount
		nc.AvailableAfter = &after
		left = after
	}
	nc.Empty = left <= 0
	f := func(n int64) string { return money.Format(n) + " " + c.Currency }
	switch {
	case !nc.Empty:
		nc.Notice = fmt.Sprintf("Draft saved under %s; %s available this month.", c.Name, f(left))
	case avail <= 0:
		nc.Notice = fmt.Sprintf("Draft saved under %s, but it has no money this month (%s). You can assign from Ready to Assign (%s) when you confirm.", c.Name, f(avail), f(rta))
	case left == 0:
		nc.Notice = fmt.Sprintf("Draft saved under %s; this spend uses the last of it, so nothing is left this month. Ready to Assign has %s.", c.Name, f(rta))
	default:
		nc.Notice = fmt.Sprintf("Draft saved under %s, but this spend overspends it by %s. You can assign from Ready to Assign (%s) when you confirm.", c.Name, f(-left), f(rta))
	}
	return nc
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

func (s *Server) suggest(userID int64, text string, currency *string) *int64 {
	if s.Classifier == nil {
		return nil
	}
	cats, err := s.Ledger.ListCategories(userID)
	if err != nil {
		return nil
	}
	payees, err := s.Ledger.TopPayees(userID, 8)
	if err != nil {
		return nil
	}
	criteria := map[string]string{}
	byName := map[string]int64{}
	ambiguous := map[string]bool{}
	add := func(key string, id int64) {
		if old, ok := byName[key]; ok && old != id {
			ambiguous[key] = true
		}
		byName[key] = id
	}
	for _, c := range cats {
		if c.Hidden || (currency != nil && c.Currency != *currency) {
			continue
		}
		label := fmt.Sprintf("%s (%s)", c.Name, c.Currency)
		criteria[label] = c.Name + " expenses in " + c.Currency
		if p := payees[c.ID]; len(p) > 0 {
			criteria[label] += ". Past examples: " + strings.Join(p, ", ")
		}
		add(label, c.ID)
		add(c.Name, c.ID)
	}
	if len(criteria) == 0 {
		return nil
	}
	choice, err := s.Classifier.Classify(text, criteria)
	if err != nil {
		return nil
	}
	if id, ok := byName[choice]; ok && !ambiguous[choice] {
		return &id
	}
	return nil
}

func (s *Server) suggestCategory(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Text     string `json:"text"`
		Currency string `json:"currency"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	cur, err := money.ParseCurrency(body.Currency)
	if err != nil {
		writeErr(w, err)
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		writeErr(w, fmt.Errorf("text is required"))
		return
	}
	c := string(cur)
	writeJSON(w, http.StatusOK, map[string]*int64{"category_id": s.suggest(u.ID, body.Text, &c)})
}

func laPazTZ() *time.Location {
	if loc, err := time.LoadLocation("America/La_Paz"); err == nil {
		return loc
	}
	return time.FixedZone("America/La_Paz", -4*3600)
}
