package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/mauriballes/budget/internal/auth"
)

// resetPassword is the "reset-password <email>" subcommand: it reads the new
// password from the first line of in, sets it, and signs out all of the
// user's sessions. Run it on the host, inside the container:
//
//	podman exec -i budget /app reset-password you@example.com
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
