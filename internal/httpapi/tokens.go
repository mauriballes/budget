package httpapi

import (
	"net/http"
	"strconv"

	"app/internal/auth"
)

func (s *Server) createToken(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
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
	plain, prefix, err := auth.CreateToken(ctx, u.ID, body.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"token": plain, "prefix": prefix, "name": body.Name})
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	toks, err := auth.ListTokens(ctx, u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toks)
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := auth.DeleteToken(ctx, u.ID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
