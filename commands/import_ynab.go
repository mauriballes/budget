package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"sort"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/internal/auth"
	"app/internal/ledger"
	"app/internal/ynab"
	"app/services"
)

type ImportYNAB struct {
	plans  planIDs
	dryRun bool
}

type planIDs []string

func (p *planIDs) String() string      { return strings.Join(*p, ",") }
func (p *planIDs) Set(id string) error { *p = append(*p, id); return nil }

func (*ImportYNAB) Name() string { return "import-ynab" }

func (*ImportYNAB) Description() string {
	return "Import YNAB plans (one per currency) into an approved user's empty first budget; YNAB_PAT holds the token"
}

func (i *ImportYNAB) Flags(flags *flag.FlagSet) {
	i.plans = nil
	flags.Var(&i.plans, "plan", "YNAB plan `id` to import; repeat once per currency")
	flags.BoolVar(&i.dryRun, "dry-run", false, "Import and check, then roll everything back")
}

func (*ImportYNAB) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The user to import into", Required: true}}
}

func (i *ImportYNAB) Run(ctx context.Context, c *console.Console) error {
	client := services.From(ctx).YNAB
	if client.Token == "" {
		return fmt.Errorf("set YNAB_PAT to a YNAB personal access token")
	}
	email := c.Args[0]
	u, err := auth.ByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("no user %q: %w", email, err)
	}
	if u.Status != "active" {
		return fmt.Errorf("user %q is %s; approve them first", email, u.Status)
	}

	if len(i.plans) == 0 {
		plans, err := client.ListPlans()
		if err != nil {
			return err
		}
		for _, p := range plans {
			c.Linef("%s  %s  %s", p.ID, p.CurrencyFormat.ISOCode, p.Name)
		}
		c.Line("Import with: --plan <id> (one per currency), --dry-run first.")
		return nil
	}
	var plans []*ynab.Plan
	for _, id := range i.plans {
		p, err := client.GetPlan(id)
		if err != nil {
			return err
		}
		plans = append(plans, p)
	}
	budget, err := ledger.FirstBudget(ctx, u.ID)
	if err != nil {
		return err
	}
	if budget.Access != ledger.AccessOwner {
		return fmt.Errorf("user %q has no budget of their own; create one first", email)
	}
	rep, err := ynab.Import(ctx, budget.ID, plans, time.Now(), i.dryRun)
	if rep != nil {
		printReport(c, rep, err)
	}
	if err != nil {
		return fmt.Errorf("nothing imported: %w", err)
	}
	if rep.Committed {
		c.Line("imported.")
	} else {
		c.Line("dry run: nothing written.")
	}
	return nil
}

func printReport(c *console.Console, rep *ynab.Report, err error) {
	curs := make([]string, 0, len(rep.Counts))
	for cur := range rep.Counts {
		curs = append(curs, cur)
	}
	sort.Strings(curs)
	for _, cur := range curs {
		line := cur + ":"
		keys := make([]string, 0, len(rep.Counts[cur]))
		for k := range rep.Counts[cur] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			line += fmt.Sprintf(" %s %d,", k, rep.Counts[cur][k])
		}
		c.Line(line)
	}
	for _, d := range rep.Differences {
		c.Line("DIFFERENT: " + d)
	}
	if err == nil || errors.Is(err, ynab.ErrMismatch) {
		c.Linef("check: %d differences", len(rep.Differences))
	}
}
