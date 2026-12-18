package store_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/store/storetest"
)

func add(a store.Application) func([]store.Application) ([]store.Application, error) {
	return func(apps []store.Application) ([]store.Application, error) { return append(apps, a), nil }
}

func TestLoad(t *testing.T) {
	check := func(a store.Application) error {
		if a.Stage != "Applied" {
			return errors.New("bad stage")
		}
		return nil
	}
	rec := `{"id": "a", "stage": "Applied"}`
	for _, c := range []struct{ name, data, want string }{
		{"valid", `{"version": 1, "applications": [` + rec + `]}`, ""},
		{"null list", `{"version": 1, "applications": null}`, ""},
		{"not JSON", `{"version": 1,`, "invalid JSON: "},
		{"empty file", ``, "invalid JSON: "},
		{"unknown key", `{"version": 1, "applications": [], "extra": 1}`, "invalid JSON: "},
		{"trailing data", `{"version": 1, "applications": []} {}`, "invalid JSON: "},
		{"version 2", `{"version": 2, "applications": []}`, "unsupported version 2"},
		{"failed check", `{"version": 1, "applications": [` + rec + `, {"id": "b", "stage": "X"}]}`, "record 2: bad stage"},
		{"duplicate id", `{"version": 1, "applications": [` + rec + `, ` + rec + `]}`, "duplicate id a"},
	} {
		t.Run("M1-T02 "+c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "applications.json")
			if err := os.WriteFile(path, []byte(c.data), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := store.Open(path, check)
			if c.want == "" && err != nil {
				t.Fatalf("refused: %v", err)
			}
			if c.want != "" && (err == nil || !strings.HasPrefix(err.Error(), c.want)) {
				t.Fatalf("error %v, want %q", err, c.want)
			}
			if after, _ := os.ReadFile(path); string(after) != c.data {
				t.Error("loading changed the file")
			}
		})
	}
}

func TestSaveAndReload(t *testing.T) { // M1-T03
	dir := filepath.Join(t.TempDir(), "new")
	path := filepath.Join(dir, "applications.json")
	s, err := store.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("loading a missing file created its folder")
	}
	want := storetest.Generate(2, time.Now())
	for _, a := range want {
		if err := s.Mutate(add(a)); err != nil {
			t.Fatal(err)
		}
	}
	s, err = store.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range s.All() {
		if !got.UpdatedAt.Equal(want[i].UpdatedAt) {
			t.Errorf("updated_at %v, want %v", got.UpdatedAt, want[i].UpdatedAt)
		}
		got.UpdatedAt = want[i].UpdatedAt
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("got %+v, want %+v", got, want[i])
		}
	}
	for p, mode := range map[string]os.FileMode{dir: 0o700, path: 0o600} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != mode {
			t.Errorf("%s: mode %v (%v), want %v", p, fi.Mode().Perm(), err, mode)
		}
	}
}

func TestMutateWritesNothing(t *testing.T) { // M1-T03
	path := filepath.Join(t.TempDir(), "applications.json")
	seed := storetest.Generate(1, time.Now())
	storetest.Write(t, path, seed)
	before, _ := os.ReadFile(path)
	s, err := store.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	unchanged := func(when string) {
		t.Helper()
		if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
			t.Errorf("%s: file changed", when)
		}
		if got := s.All(); len(got) != 1 || got[0].Company != seed[0].Company {
			t.Errorf("%s: memory changed: %v", when, got)
		}
	}
	fails := func(err error) func([]store.Application) ([]store.Application, error) {
		return func(apps []store.Application) ([]store.Application, error) {
			apps[0].Company = "changed" // a copy: must not reach the store
			return nil, err
		}
	}
	if err := s.Mutate(fails(store.ErrNoChange)); err != nil {
		t.Errorf("ErrNoChange: got %v", err)
	}
	unchanged("ErrNoChange")
	boom := errors.New("boom")
	if err := s.Mutate(fails(boom)); err != boom {
		t.Errorf("callback error: got %v", err)
	}
	unchanged("callback error")

	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	var saveErr *store.SaveError
	if err := s.Mutate(add(store.Application{ID: "x"})); !errors.As(err, &saveErr) {
		t.Errorf("failed save: got %v", err)
	}
	unchanged("failed save")
}
