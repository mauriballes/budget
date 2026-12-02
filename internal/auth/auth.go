package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrPending      = errors.New("pending approval")
	ErrRejected     = errors.New("rejected")
	ErrEmailTaken   = errors.New("email taken")
	ErrInvalidLogin = errors.New("invalid email or password")
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Status       string
	IsAdmin      bool
	CreatedAt    string
}

func Register(ctx context.Context, email, password, adminEmail string) (*User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) < 8 {
		return nil, fmt.Errorf("email required and password at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	status := "pending"
	admin := strings.EqualFold(email, adminEmail) && adminEmail != ""
	if admin {
		status = "active"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := db.From(ctx).ExecContext(ctx,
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

func Authenticate(ctx context.Context, email, password string) (*User, error) {
	u, err := ByEmail(ctx, email)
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

func ByEmail(ctx context.Context, email string) (*User, error) {
	return scanUser(db.From(ctx).QueryRowContext(ctx,
		`SELECT id, email, password_hash, status, is_admin, created_at FROM users WHERE email = ? COLLATE NOCASE`,
		strings.TrimSpace(email),
	))
}

func ByID(ctx context.Context, id int64) (*User, error) {
	return scanUser(db.From(ctx).QueryRowContext(ctx,
		`SELECT id, email, password_hash, status, is_admin, created_at FROM users WHERE id = ?`, id,
	))
}

func scanUser(row *sql.Row) (*User, error) {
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

func ListUsers(ctx context.Context) ([]User, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, email, password_hash, status, is_admin, created_at FROM users ORDER BY id`)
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

func SetStatus(ctx context.Context, id int64, status string) error {
	if status != "active" && status != "rejected" && status != "pending" {
		return fmt.Errorf("invalid status")
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE users SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func SetPassword(ctx context.Context, userID int64, password, keepSession string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.From(ctx).ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, string(hash), userID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		_, err = db.From(ctx).ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id != ?`, userID, keepSession)
		return err
	})
}

func CreateSession(ctx context.Context, userID int64, ttl time.Duration) (string, time.Time, error) {
	id, err := randomHex(32)
	if err != nil {
		return "", time.Time{}, err
	}
	exp := time.Now().UTC().Add(ttl)
	_, err = db.From(ctx).ExecContext(ctx, `INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, id, userID, exp.Format(time.RFC3339))
	return id, exp, err
}

func UserForSession(ctx context.Context, id string) (*User, error) {
	var userID int64
	var expStr string
	err := db.From(ctx).QueryRowContext(ctx, `SELECT user_id, expires_at FROM sessions WHERE id = ?`, id).Scan(&userID, &expStr)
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
	u, err := ByID(ctx, userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if u.Status != "active" {
		return nil, ErrUnauthorized
	}
	return u, nil
}

func DeleteSession(ctx context.Context, id string) error {
	_, err := db.From(ctx).ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func CreateToken(ctx context.Context, userID int64, name string) (plaintext string, prefix string, err error) {
	secret, err := randomHex(24)
	if err != nil {
		return "", "", err
	}
	plaintext = "bgt_" + secret
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])
	prefix = plaintext[:11]
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = db.From(ctx).ExecContext(ctx,
		`INSERT INTO agent_tokens (user_id, name, token_hash, prefix, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, name, hash, prefix, now,
	)
	return plaintext, prefix, err
}

func UserForToken(ctx context.Context, plaintext string) (*User, error) {
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])
	var userID int64
	err := db.From(ctx).QueryRowContext(ctx, `SELECT user_id FROM agent_tokens WHERE token_hash = ?`, hash).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	u, err := ByID(ctx, userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if u.Status != "active" {
		return nil, ErrUnauthorized
	}
	return u, nil
}

func ListTokens(ctx context.Context, userID int64) ([]Token, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, name, prefix, created_at FROM agent_tokens WHERE user_id = ? ORDER BY id`, userID)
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

func DeleteToken(ctx context.Context, userID, id int64) error {
	res, err := db.From(ctx).ExecContext(ctx, `DELETE FROM agent_tokens WHERE id = ? AND user_id = ?`, id, userID)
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
