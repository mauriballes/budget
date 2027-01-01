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
	ErrNotFound             = errors.New("not found")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrForbidden            = errors.New("forbidden")
	ErrPending              = errors.New("pending approval")
	ErrRejected             = errors.New("rejected")
	ErrEmailTaken           = errors.New("email taken")
	ErrRegistrationDisabled = errors.New("registration is closed")
	ErrInvalidLogin         = errors.New("invalid email or password")
)

const (
	PermissionNotes = "notes"
	PermissionFull  = "full"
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
	return &User{ID: id, Email: email, PasswordHash: string(hash), Status: status, IsAdmin: admin, CreatedAt: now}, nil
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

func SetLabsYearPlan(ctx context.Context, userID int64, on bool) error {
	_, err := db.From(ctx).ExecContext(ctx, `UPDATE users SET labs_year_plan = ? WHERE id = ?`, on, userID)
	return err
}

func SetLabsRebalance(ctx context.Context, userID int64, on bool) error {
	_, err := db.From(ctx).ExecContext(ctx, `UPDATE users SET labs_rebalance = ? WHERE id = ?`, on, userID)
	return err
}

func SetPassword(ctx context.Context, userID int64, password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, string(hash), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func CreateToken(ctx context.Context, userID, budgetID int64, name, permission string) (plaintext string, prefix string, err error) {
	if permission != PermissionNotes && permission != PermissionFull {
		return "", "", fmt.Errorf("permission must be notes or full")
	}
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
		`INSERT INTO agent_tokens (user_id, budget_id, name, token_hash, prefix, permission, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, budgetID, name, hash, prefix, permission, now,
	)
	return plaintext, prefix, err
}

func UserForToken(ctx context.Context, plaintext string) (*User, *Token, error) {
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])
	var userID int64
	var token Token
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT t.user_id, t.budget_id, t.permission FROM agent_tokens t JOIN budgets b ON b.id = t.budget_id
		 WHERE t.token_hash = ? AND b.deleted_at IS NULL`, hash,
	).Scan(&userID, &token.BudgetID, &token.Permission)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrUnauthorized
		}
		return nil, nil, err
	}
	u, err := ByID(ctx, userID)
	if err != nil {
		return nil, nil, ErrUnauthorized
	}
	if u.Status != "active" {
		return nil, nil, ErrUnauthorized
	}
	return u, &token, nil
}

func ListTokens(ctx context.Context, userID int64) ([]Token, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT t.id, t.name, t.prefix, t.permission, t.created_at, b.id, b.name
		 FROM agent_tokens t JOIN budgets b ON b.id = t.budget_id WHERE t.user_id = ? AND b.deleted_at IS NULL ORDER BY t.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Token
	for rows.Next() {
		var t Token
		if err := rows.Scan(&t.ID, &t.Name, &t.Prefix, &t.Permission, &t.CreatedAt, &t.BudgetID, &t.BudgetName); err != nil {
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
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Permission string `json:"permission"`
	CreatedAt  string `json:"created_at"`
	BudgetID   int64  `json:"budget_id"`
	BudgetName string `json:"budget_name"`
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
