package httpapi

import (
	"net/http"
	"strconv"

	"github.com/mauriballes/budget/internal/auth"
)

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
