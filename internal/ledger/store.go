package ledger

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

var ErrConflict = errors.New("conflict")

var errBadDate = errors.New("date must be YYYY-MM-DD")

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func laPaz() *time.Location {
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		return time.FixedZone("America/La_Paz", -4*3600)
	}
	return loc
}

func dateOrToday(date string) (string, error) {
	if date == "" {
		return time.Now().In(laPaz()).Format("2006-01-02"), nil
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", errBadDate
	}
	return date, nil
}

func validMonth(m string) bool {
	_, err := time.Parse("2006-01", m)
	return err == nil && len(m) == 7
}

func monthEnd(m string) string {
	t, err := time.Parse("2006-01", m)
	if err != nil {
		return m + "-28"
	}
	next := t.AddDate(0, 1, 0)
	last := next.AddDate(0, 0, -1)
	return last.Format("2006-01-02")
}
