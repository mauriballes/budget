package httpapi

import (
	"net/http"
	"time"

	"app/internal/auth"
	"app/internal/ledger"
)

func (s *Server) plan(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(time.FixedZone("America/La_Paz", -4*3600)).Format("2006-01")
	}
	p, err := ledger.MonthPlan(ctx, u.ID, month)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
