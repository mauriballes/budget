package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/mauriballes/budget/internal/auth"
)

func resetPassword(conn *sql.DB, email string, in io.Reader) error {
	u, err := (&auth.Store{DB: conn}).ByEmail(email)
	if err != nil {
		return fmt.Errorf("no user %q: %w", email, err)
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	password := strings.TrimRight(line, "\r\n")
	return (&auth.Store{DB: conn}).SetPassword(u.ID, password, "")
}
