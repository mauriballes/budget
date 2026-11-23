package main

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/ledger"
	"github.com/mauriballes/budget/internal/ynab"
)

const importUsage = "usage: YNAB_PAT=... app import-ynab <email> [--plan <id>]... [--dry-run]"

// importYNAB is the "import-ynab" subcommand. With no --plan it lists the
// token's plans; otherwise it imports them into the user's empty ledger.
// The token comes only from YNAB_PAT so it stays out of shell history and ps.
// On Danma, inside the container:
//
//	podman exec -e YNAB_PAT budget /app import-ynab you@example.com --plan <id> --dry-run
func importYNAB(conn *sql.DB, client *ynab.Client, args []string, now time.Time, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf(importUsage)
	}
	email, ids, dryRun := args[0], []string{}, false
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "--dry-run":
			dryRun = true
		case args[i] == "--plan" && i+1 < len(args):
			ids = append(ids, args[i+1])
			i++
		default:
			return fmt.Errorf(importUsage)
		}
	}
	if client.Token == "" {
		return fmt.Errorf("set YNAB_PAT to a YNAB personal access token")
	}
	u, err := (&auth.Store{DB: conn}).ByEmail(email)
	if err != nil {
		return fmt.Errorf("no user %q: %w", email, err)
	}
	if u.Status != "active" {
		return fmt.Errorf("user %q is %s; approve them first", email, u.Status)
	}

	if len(ids) == 0 {
		plans, err := client.ListPlans()
		if err != nil {
			return err
		}
		for _, p := range plans {
			fmt.Fprintf(out, "%s  %s  %s\n", p.ID, p.CurrencyFormat.ISOCode, p.Name)
		}
		fmt.Fprintln(out, "Import with: --plan <id> (one per currency), --dry-run first.")
		return nil
	}
	var plans []*ynab.Plan
	for _, id := range ids {
		p, err := client.GetPlan(id)
		if err != nil {
			return err
		}
		plans = append(plans, p)
	}
	rep, err := ynab.Import(&ledger.Store{DB: conn}, u.ID, plans, now, dryRun)
	if rep != nil {
		curs := make([]string, 0, len(rep.Counts))
		for c := range rep.Counts {
			curs = append(curs, c)
		}
		sort.Strings(curs)
		for _, c := range curs {
			fmt.Fprintf(out, "%s:", c)
			keys := make([]string, 0, len(rep.Counts[c]))
			for k := range rep.Counts[c] {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(out, " %s %d,", k, rep.Counts[c][k])
			}
			fmt.Fprintln(out)
		}
		for _, d := range rep.Differences {
			fmt.Fprintln(out, "DIFFERENT:", d)
		}
		if err == nil || errors.Is(err, ynab.ErrMismatch) {
			fmt.Fprintf(out, "check: %d differences\n", len(rep.Differences))
		}
	}
	if err != nil {
		return fmt.Errorf("nothing imported: %w", err)
	}
	if rep.Committed {
		fmt.Fprintln(out, "imported.")
	} else {
		fmt.Fprintln(out, "dry run: nothing written.")
	}
	return nil
}

func runImportYNAB(conn *sql.DB, args []string) error {
	return importYNAB(conn, ynab.NewClient(os.Getenv("YNAB_PAT")), args, time.Now(), os.Stdout)
}
