package tracker_test

import (
	"slices"
	"testing"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker/trackertest"
)

func TestDue(t *testing.T) {
	app := func(n, company, followUp string) store.Application {
		return store.Application{ID: id(n), Company: company, Stage: "Applied", FollowUp: followUp}
	}
	for _, c := range []struct {
		name, today string
		seed        []store.Application
		want        []string // company and overdue label, in order
	}{
		{"TC-M2-09 due by today only, oldest first", "2026-12-17", []store.Application{
			app("1", "Tomorrow", "2026-12-18"), app("2", "Today", "2026-12-17"), app("3", "None", ""), app("4", "Yesterday", "2026-12-16"),
		}, []string{"Yesterday: Overdue by 1 day", "Today: "}},
		{"TC-M2-09 ties by company in any case, then id", "2026-12-17", []store.Application{
			app("4", "beta", "2026-12-17"), app("3", "Gamma", "2026-12-17"), app("2", "Alpha", "2026-12-17"), app("1", "Beta", "2026-12-17"),
		}, []string{"Alpha: ", "Beta: ", "beta: ", "Gamma: "}},
		{"TC-M2-10 labels", "2026-12-17", []store.Application{
			app("1", "Now", "2026-12-17"), app("2", "One", "2026-12-16"), app("3", "Two", "2026-12-15"),
		}, []string{"Two: Overdue by 2 days", "One: Overdue by 1 day", "Now: "}},
		{"TC-M2-10 over a leap day", "2028-03-01", []store.Application{
			app("1", "A", "2028-02-28"), app("2", "B", "2028-02-29"),
		}, []string{"A: Overdue by 2 days", "B: Overdue by 1 day"}},
		{"TC-M2-10 over the year end", "2027-01-01", []store.Application{app("1", "A", "2026-12-31")},
			[]string{"A: Overdue by 1 day"}},
		{"TC-M2-11 nothing due", "2026-12-17", []store.Application{app("1", "A", "2026-12-18"), app("2", "B", "")}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, _ := trackertest.New(t, c.today, c.seed)
			v := tr.List()
			var got []string
			for _, d := range v.Due {
				got = append(got, d.Company+": "+d.Overdue)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("due %q, want %q", got, c.want)
			}
			if len(v.Apps) != len(c.seed) {
				t.Errorf("%d applications listed, want all %d", len(v.Apps), len(c.seed))
			}
		})
	}
}
