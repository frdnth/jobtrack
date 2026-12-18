// Package store keeps the applications in one JSON file, replaced atomically on each change (ADR-001).
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const version = 1

// Application is one stored record.
type Application struct {
	ID          string    `json:"id"`
	Company     string    `json:"company"`
	JobTitle    string    `json:"job_title"`
	JobURL      string    `json:"job_url"`
	DateApplied string    `json:"date_applied"` // "" or YYYY-MM-DD
	Notes       string    `json:"notes"`
	Stage       string    `json:"stage"`
	FollowUp    string    `json:"follow_up"` // "" or YYYY-MM-DD
	UpdatedAt   time.Time `json:"updated_at"`
}

type file struct {
	Version      int           `json:"version"`
	Applications []Application `json:"applications"`
}

// ErrNoChange is what a Mutate callback returns to write nothing. Callers of Mutate never see it.
var ErrNoChange = errors.New("store: no change")

// SaveError says a change didn't reach the disk. Memory and file are as they were before it.
type SaveError struct{ Err error }

func (e *SaveError) Error() string { return "could not save: " + e.Err.Error() }
func (e *SaveError) Unwrap() error { return e.Err }

// Store holds every application in memory. It is safe for concurrent use.
type Store struct {
	path string
	mu   sync.RWMutex
	apps []Application
}

// Open loads path. A missing file is an empty store. check, if not nil, runs on every loaded
// record. Open never writes, so a file it refuses stays as it is.
func Open(path string, check func(Application) error) (*Store, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Store{path: path}, nil
	}
	if err != nil {
		return nil, err
	}
	apps, err := decode(b, check)
	if err != nil {
		return nil, err
	}
	return &Store{path: path, apps: apps}, nil
}

func decode(b []byte, check func(Application) error) ([]Application, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f file
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, errors.New("invalid JSON: unexpected data after the end")
	}
	if f.Version != version {
		return nil, fmt.Errorf("unsupported version %d", f.Version)
	}
	seen := make(map[string]bool, len(f.Applications))
	for i, a := range f.Applications {
		if check != nil {
			if err := check(a); err != nil {
				return nil, fmt.Errorf("record %d: %w", i+1, err)
			}
		}
		if seen[a.ID] {
			return nil, fmt.Errorf("duplicate id %s", a.ID)
		}
		seen[a.ID] = true
	}
	return f.Applications, nil
}

// All returns a copy of every application, in file order.
func (s *Store) All() []Application {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.apps)
}

// Mutate runs fn on a copy of the list while holding the write lock; fn returns the full new list.
// If fn returns ErrNoChange, nothing is written and Mutate returns nil. Any other error from fn is
// returned as is, with nothing written. Otherwise the list is saved, and it replaces the one in
// memory only if the save succeeds; a failed save returns *SaveError.
func (s *Store) Mutate(fn func(apps []Application) ([]Application, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	apps, err := fn(slices.Clone(s.apps))
	if errors.Is(err, ErrNoChange) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := save(s.path, apps); err != nil {
		slog.Error("save failed", "err", err, "path", s.path)
		return &SaveError{Err: err}
	}
	s.apps = apps
	return nil
}

// save writes a temp file next to path, flushes it to disk and renames it over path, so path
// always holds either the old list or the new one, whole.
func save(path string, apps []Application) (err error) {
	b, err := json.MarshalIndent(file{Version: version, Applications: apps}, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".applications-*.tmp") // mode 0600
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close() // closing twice is harmless
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(b); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
