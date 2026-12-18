package tracker

import "testing"

func TestDates(t *testing.T) { // M1-T05
	for _, c := range []struct{ name, date, want string }{
		{"leap day", "2028-02-22", "2028-02-29"},
		{"over a leap day", "2028-02-24", "2028-03-02"},
		{"over a leap day to the 3rd", "2028-02-25", "2028-03-03"},
		{"month end", "2026-12-28", "2027-01-04"},
		{"year end", "2026-12-30", "2027-01-06"},
		{"over a DST change", "2026-03-27", "2026-04-03"},
	} {
		if got := addDays(c.date, 7); got != c.want {
			t.Errorf("%s: %s + 7 = %s, want %s", c.name, c.date, got, c.want)
		}
	}
	for _, c := range []struct {
		from, to string
		want     int
	}{
		{"2028-02-28", "2028-03-01", 2}, // leap year
		{"2026-02-28", "2026-03-01", 1},
		{"2026-12-14", "2026-12-17", 3},
		{"2026-03-27", "2026-04-03", 7}, // over a DST change
		{"2026-12-17", "2026-12-17", 0},
		{"2026-12-18", "2026-12-17", -1},
	} {
		if got := daysBetween(c.from, c.to); got != c.want {
			t.Errorf("%s to %s = %d days, want %d", c.from, c.to, got, c.want)
		}
	}
	for s, want := range map[string]bool{
		"2028-02-29": true, "2026-02-29": false, "2026-02-30": false, "2026-2-3": false, "17/12/2026": false, "": false,
	} {
		if _, ok := parseDate(s); ok != want {
			t.Errorf("parseDate(%q) ok = %v, want %v", s, ok, want)
		}
	}
}
