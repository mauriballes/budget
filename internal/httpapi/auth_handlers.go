package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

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

// changePassword needs the session cookie and the current password; an agent
// token alone cannot change it.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, u *auth.User) {
	c, err := r.Cookie("session")
	if err != nil || strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		writeErr(w, auth.ErrForbidden)
		return
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(body.CurrentPassword)) != nil {
		writeErr(w, fmt.Errorf("current password is wrong"))
		return
	}
	if err := s.Auth.SetPassword(u.ID, body.NewPassword, c.Value); err != nil {
		writeErr(w, err)
		return
	}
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
