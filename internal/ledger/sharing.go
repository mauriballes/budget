package ledger

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/db"
)

const invitationLifetime = 7 * 24 * time.Hour

var (
	ErrNotOwner          = errors.New("only the owner can manage sharing")
	ErrInvitationInvalid = errors.New("this invitation is no longer valid")
)

type Member struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Access string `json:"access"`
	Status string `json:"status"`
}

type Invitation struct {
	ID         int64  `json:"id"`
	BudgetID   int64  `json:"-"`
	BudgetName string `json:"budget_name"`
	OwnerEmail string `json:"owner_email"`
	Email      string `json:"email"`
	Access     string `json:"access"`
	ExpiresAt  string `json:"expires_at"`
}

const selectInvitations = `SELECT i.id, i.budget_id, b.name, u.email, i.email, i.access, i.expires_at
	FROM budget_invitations i JOIN budgets b ON b.id = i.budget_id JOIN users u ON u.id = b.user_id `

func requireOwner(ctx context.Context, userID, budgetID int64) (*Budget, error) {
	budget, err := GetBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	if budget.Access != AccessOwner {
		return nil, ErrNotOwner
	}
	return budget, nil
}

func validAccess(access string) error {
	if access != AccessView && access != AccessEdit {
		return fmt.Errorf("access must be view or edit")
	}
	return nil
}

func ListMembers(ctx context.Context, budgetID int64) ([]Member, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT m.user_id, u.email, m.access, u.status FROM budget_members m JOIN users u ON u.id = m.user_id
		 WHERE m.budget_id = ? ORDER BY u.email`, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Email, &m.Access, &m.Status); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func SetMemberAccess(ctx context.Context, userID, budgetID, memberID int64, access string) error {
	if err := validAccess(access); err != nil {
		return err
	}
	if _, err := requireOwner(ctx, userID, budgetID); err != nil {
		return err
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE budget_members SET access = ? WHERE budget_id = ? AND user_id = ?`, access, budgetID, memberID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func RemoveMember(ctx context.Context, userID, budgetID, memberID int64) error {
	if userID != memberID {
		if _, err := requireOwner(ctx, userID, budgetID); err != nil {
			return err
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.From(ctx).ExecContext(ctx, `DELETE FROM budget_members WHERE budget_id = ? AND user_id = ?`, budgetID, memberID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		_, err = db.From(ctx).ExecContext(ctx, `DELETE FROM agent_tokens WHERE budget_id = ? AND user_id = ?`, budgetID, memberID)
		return err
	})
}

func Invite(ctx context.Context, userID, budgetID int64, email, access string, signupsOpen bool) (token string, err error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return "", fmt.Errorf("enter a valid email")
	}
	if err := validAccess(access); err != nil {
		return "", err
	}
	budget, err := requireOwner(ctx, userID, budgetID)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(email, budget.OwnerEmail) {
		return "", fmt.Errorf("you already own this budget")
	}
	members, err := ListMembers(ctx, budgetID)
	if err != nil {
		return "", err
	}
	for _, m := range members {
		if strings.EqualFold(m.Email, email) {
			return "", fmt.Errorf("this budget is already shared with %s", m.Email)
		}
	}
	var status string
	err = db.From(ctx).QueryRowContext(ctx, `SELECT status FROM users WHERE email = ? COLLATE NOCASE`, email).Scan(&status)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !signupsOpen {
			return "", fmt.Errorf("no account uses %s, and signups are closed. An administrator has to open them before you can invite this person.", email)
		}
	case err != nil:
		return "", err
	case status == "pending":
		return "", fmt.Errorf("the account %s is waiting for admin approval. Invite them again once they are approved.", email)
	case status != "active":
		return "", fmt.Errorf("no approved account uses %s", email)
	}
	token = rand.Text()
	_, err = db.From(ctx).ExecContext(ctx,
		`INSERT INTO budget_invitations (budget_id, email, access, token_hash, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT (budget_id, email) DO UPDATE SET access = excluded.access, token_hash = excluded.token_hash,
		 created_at = excluded.created_at, expires_at = excluded.expires_at`,
		budgetID, email, access, hashToken(token), now(), time.Now().UTC().Add(invitationLifetime).Format(time.RFC3339),
	)
	return token, err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func ListInvitations(ctx context.Context, budgetID int64) ([]Invitation, error) {
	rows, err := db.From(ctx).QueryContext(ctx, selectInvitations+`WHERE i.budget_id = ? AND i.expires_at > ? ORDER BY i.email`, budgetID, now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invitation{}
	for rows.Next() {
		var i Invitation
		if err := rows.Scan(&i.ID, &i.BudgetID, &i.BudgetName, &i.OwnerEmail, &i.Email, &i.Access, &i.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func CancelInvitation(ctx context.Context, userID, budgetID, id int64) error {
	if _, err := requireOwner(ctx, userID, budgetID); err != nil {
		return err
	}
	res, err := db.From(ctx).ExecContext(ctx, `DELETE FROM budget_invitations WHERE id = ? AND budget_id = ?`, id, budgetID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func FindInvitation(ctx context.Context, token string) (*Invitation, error) {
	var i Invitation
	err := db.From(ctx).QueryRowContext(ctx, selectInvitations+`WHERE i.token_hash = ? AND i.expires_at > ? AND b.deleted_at IS NULL`, hashToken(token), now()).
		Scan(&i.ID, &i.BudgetID, &i.BudgetName, &i.OwnerEmail, &i.Email, &i.Access, &i.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvitationInvalid
	}
	return &i, err
}

func AcceptInvitation(ctx context.Context, userID int64, token string) (*Budget, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*Budget, error) {
		invitation, err := FindInvitation(ctx, token)
		if err != nil {
			return nil, err
		}
		var email string
		if err := db.From(ctx).QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, userID).Scan(&email); err != nil {
			return nil, err
		}
		if !strings.EqualFold(email, invitation.Email) {
			return nil, fmt.Errorf("this invitation is for %s", invitation.Email)
		}
		if _, err := db.From(ctx).ExecContext(ctx, `DELETE FROM budget_invitations WHERE id = ?`, invitation.ID); err != nil {
			return nil, err
		}
		if _, err := db.From(ctx).ExecContext(ctx,
			`INSERT INTO budget_members (budget_id, user_id, access, created_at) VALUES (?, ?, ?, ?)`,
			invitation.BudgetID, userID, invitation.Access, now(),
		); err != nil {
			return nil, err
		}
		return GetBudget(ctx, userID, invitation.BudgetID)
	})
}
