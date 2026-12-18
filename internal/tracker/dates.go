package tracker

import "time"

// DateLayout is how dates are stored and typed. They compare as strings: fixed width, so string
// order is date order.
const DateLayout = "2006-01-02"

// today is now's calendar date in now's own time zone, the laptop's (A-006).
func today(now time.Time) string { return now.Format(DateLayout) }

// parseDate reads a YYYY-MM-DD date as UTC midnight. ok is false for anything else.
func parseDate(s string) (d time.Time, ok bool) {
	d, err := time.Parse(DateLayout, s)
	return d, err == nil && d.Format(DateLayout) == s
}

// addDays moves a valid date by n days. Working in UTC keeps daylight saving out of it.
func addDays(date string, n int) string {
	d, _ := parseDate(date)
	return d.AddDate(0, 0, n).Format(DateLayout)
}
