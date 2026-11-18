package httpapi

import (
	"net/http"
	"time"

	"github.com/mauriballes/budget/internal/auth"
)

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
