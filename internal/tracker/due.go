package tracker

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// DueItem is an application whose follow-up date has come.
type DueItem struct {
	Application
	Overdue string // "" when due today, else "Overdue by 1 day" or "Overdue by {n} days"
}

// buildDue picks the applications to follow up by today, oldest date first, then by company (FR-006).
func buildDue(apps []Application, today string) []DueItem {
	var due []DueItem
	for _, a := range apps {
		if a.FollowUp != "" && a.FollowUp <= today {
			due = append(due, DueItem{a, overdueLabel(a.FollowUp, today)})
		}
	}
	slices.SortFunc(due, func(a, b DueItem) int {
		return cmp.Or(
			cmp.Compare(a.FollowUp, b.FollowUp),
			cmp.Compare(strings.ToLower(a.Company), strings.ToLower(b.Company)),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return due
}

func overdueLabel(followUp, today string) string {
	switch n := daysBetween(followUp, today); {
	case n <= 0:
		return ""
	case n == 1:
		return "Overdue by 1 day"
	default:
		return fmt.Sprintf("Overdue by %d days", n)
	}
}
