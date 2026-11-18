package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrPending        = errors.New("pending approval")
	ErrRejected       = errors.New("rejected")
	ErrEmailTaken     = errors.New("email taken")
	ErrInvalidLogin   = errors.New("invalid email or password")
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Status       string
	IsAdmin      bool
	CreatedAt    string
}

type Store struct {
	DB         *sql.DB
	AdminEmail string
}

func (s *Store) Register(email, password string) (*User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) < 8 {
		return nil, fmt.Errorf("email required and password at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	status := "pending"
	admin := strings.EqualFold(email, s.AdminEmail) && s.AdminEmail != ""
	if admin {
		status = "active"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.DB.Exec(
		`INSERT INTO users (email, password_hash, status, is_admin, created_at) VALUES (?, ?, ?, ?, ?)`,
		email, string(hash), status, boolToInt(admin), now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{ID: id, Email: email, Status: status, IsAdmin: admin, CreatedAt: now}, nil
}

func (s *Store) Authenticate(email, password string) (*User, error) {
	u, err := s.ByEmail(email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidLogin
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidLogin
	}
	switch u.Status {
	case "pending":
		return nil, ErrPending
	case "rejected":
		return nil, ErrRejected
	}
	return u, nil
}

func (s *Store) ByEmail(email string) (*User, error) {
	return s.scanUser(s.DB.QueryRow(
		`SELECT id, email, password_hash, status, is_admin, created_at FROM users WHERE email = ? COLLATE NOCASE`,
		strings.TrimSpace(email),
	))
}

func (s *Store) ByID(id int64) (*User, error) {
	return s.scanUser(s.DB.QueryRow(
		`SELECT id, email, password_hash, status, is_admin, created_at FROM users WHERE id = ?`, id,
	))
}

func (s *Store) scanUser(row *sql.Row) (*User, error) {
	var u User
	var admin int
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &admin, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.IsAdmin = admin == 1
	return &u, nil
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.DB.Query(`SELECT id, email, password_hash, status, is_admin, created_at FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		var admin int
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &admin, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsAdmin = admin == 1
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) SetStatus(id int64, status string) error {
	if status != "active" && status != "rejected" && status != "pending" {
		return fmt.Errorf("invalid status")
	}
	res, err := s.DB.Exec(`UPDATE users SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetPassword replaces a user's password and signs out every session except
// keepSession (pass "" to sign out all of them). Agent tokens keep working.
func (s *Store) SetPassword(userID int64, password, keepSession string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(hash), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = ? AND id != ?`, userID, keepSession); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CreateSession(userID int64, ttl time.Duration) (string, time.Time, error) {
	id, err := randomHex(32)
	if err != nil {
		return "", time.Time{}, err
	}
	exp := time.Now().UTC().Add(ttl)
	_, err = s.DB.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, id, userID, exp.Format(time.RFC3339))
	return id, exp, err
}

func (s *Store) UserForSession(id string) (*User, error) {
	var userID int64
	var expStr string
	err := s.DB.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE id = ?`, id).Scan(&userID, &expStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	exp, err := time.Parse(time.RFC3339, expStr)
	if err != nil || time.Now().UTC().After(exp) {
		return nil, ErrUnauthorized
	}
	u, err := s.ByID(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if u.Status != "active" {
		return nil, ErrUnauthorized
	}
	return u, nil
}

func (s *Store) DeleteSession(id string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (s *Store) CreateToken(userID int64, name string) (plaintext string, prefix string, err error) {
	secret, err := randomHex(24)
	if err != nil {
		return "", "", err
	}
	plaintext = "bgt_" + secret
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])
	prefix = plaintext[:11]
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.DB.Exec(
		`INSERT INTO agent_tokens (user_id, name, token_hash, prefix, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, name, hash, prefix, now,
	)
	return plaintext, prefix, err
}

func (s *Store) UserForToken(plaintext string) (*User, error) {
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])
	var userID int64
	err := s.DB.QueryRow(`SELECT user_id FROM agent_tokens WHERE token_hash = ?`, hash).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	u, err := s.ByID(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if u.Status != "active" {
		return nil, ErrUnauthorized
	}
	return u, nil
}

func (s *Store) ListTokens(userID int64) ([]Token, error) {
	rows, err := s.DB.Query(`SELECT id, name, prefix, created_at FROM agent_tokens WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Token
	for rows.Next() {
		var t Token
		if err := rows.Scan(&t.ID, &t.Name, &t.Prefix, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) DeleteToken(userID, id int64) error {
	res, err := s.DB.Exec(`DELETE FROM agent_tokens WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type Token struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"created_at"`
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
