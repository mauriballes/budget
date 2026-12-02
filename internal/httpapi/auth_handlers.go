package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"app/internal/auth"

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
	ctx := r.Context()
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	u, err := auth.Register(ctx, body.Email, body.Password, s.AdminEmail)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, userJSON(u))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	u, err := auth.Authenticate(ctx, body.Email, body.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	id, exp, err := auth.CreateSession(ctx, u.ID, 30*24*time.Hour)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.setSession(w, id, exp)
	writeJSON(w, http.StatusOK, userJSON(u))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if c, err := r.Cookie("session"); err == nil {
		_ = auth.DeleteSession(ctx, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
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
	if err := auth.SetPassword(ctx, u.ID, body.NewPassword, c.Value); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, u *auth.User) {
	writeJSON(w, http.StatusOK, userJSON(u))
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	users, err := auth.ListUsers(ctx)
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
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := auth.SetStatus(ctx, id, "active"); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "active"})
}

func (s *Server) adminReject(w http.ResponseWriter, r *http.Request, u *auth.User) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := auth.SetStatus(ctx, id, "rejected"); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}
