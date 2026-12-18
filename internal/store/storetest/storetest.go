// Package storetest writes data files for tests.
package storetest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
)

// Write puts apps in a data file in the ADR-001 format, creating its folder.
func Write(t testing.TB, path string, apps []store.Application) {
	t.Helper()
	b, err := json.MarshalIndent(map[string]any{"version": 1, "applications": apps}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Generate returns n valid records, newest first; every odd one has a follow-up due by today.
func Generate(n int, today time.Time) []store.Application {
	apps := make([]store.Application, n)
	for k := range apps {
		i := k + 1
		days := 1 + i%30
		if i%2 == 1 {
			days = -(i % 30)
		}
		apps[k] = store.Application{
			ID:        fmt.Sprintf("%032x", i),
			Company:   fmt.Sprintf("Company %d", i),
			JobTitle:  fmt.Sprintf("Job %d", i),
			Notes:     strings.Repeat("n", 1000),
			Stage:     "Applied",
			FollowUp:  today.AddDate(0, 0, days).Format("2006-01-02"),
			UpdatedAt: today.Add(-time.Duration(i) * time.Minute).UTC(),
		}
	}
	return apps
}
