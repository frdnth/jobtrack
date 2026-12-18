// Package trackertest sets up trackers for tests.
package trackertest

import (
	"path/filepath"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/store/storetest"
	"jobtrack/internal/tracker"
)

// At is a clock stopped at noon local time on date (YYYY-MM-DD).
func At(date string) func() time.Time {
	d, err := time.ParseInLocation(tracker.DateLayout, date, time.Local)
	if err != nil {
		panic(err)
	}
	return func() time.Time { return d.Add(12 * time.Hour) }
}

// New returns a tracker over a fresh data file holding seed, and the file's path. Its clock is
// stopped on date.
func New(t testing.TB, date string, seed []store.Application) (*tracker.Tracker, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "applications.json")
	storetest.Write(t, path, seed)
	s, err := store.Open(path, tracker.CheckStored)
	if err != nil {
		t.Fatal(err)
	}
	return tracker.New(s, At(date)), path
}
