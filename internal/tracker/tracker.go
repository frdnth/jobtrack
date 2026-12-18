// Package tracker holds the rules for job applications: what is valid, when to follow up, and in
// what order they are listed.
package tracker

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"jobtrack/internal/store"
)

// Application is one job application.
type Application = store.Application

var (
	ErrNotFound = errors.New("application not found")
	ErrSave     = errors.New("could not save")
)

// ValidationError is a rule the user's input broke. Msg is the text to show.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

// Input is what the user typed in a form.
type Input struct{ ID, Company, JobTitle, JobURL, DateApplied, Notes, Stage string }

// View is what the list page shows.
type View struct {
	Today string
	Due   []DueItem     // oldest follow-up first
	Apps  []Application // newest changed first
}

// Tracker applies the rules on top of a store.
type Tracker struct {
	store *store.Store
	now   func() time.Time
}

// New returns a Tracker that reads the local time from now.
func New(s *store.Store, now func() time.Time) *Tracker { return &Tracker{store: s, now: now} }

// Create adds an application. An id that is already stored means the same form was sent twice:
// nothing changes and there is no error (ADR-001).
func (t *Tracker) Create(in Input) error {
	if !ValidID(in.ID) {
		return &ValidationError{msgBadForm}
	}
	if in.Stage == "" {
		in.Stage = defaultStage
	}
	now := t.now()
	if err := validate(&in, today(now)); err != nil {
		return err
	}
	return saveErr(t.store.Mutate(func(apps []Application) ([]Application, error) {
		if index(apps, in.ID) >= 0 {
			return nil, store.ErrNoChange
		}
		return append(apps, Application{
			ID:          in.ID,
			Company:     in.Company,
			JobTitle:    in.JobTitle,
			JobURL:      in.JobURL,
			DateApplied: in.DateApplied,
			Notes:       in.Notes,
			Stage:       in.Stage,
			FollowUp:    followUpFor(in.Stage, today(now)),
			UpdatedAt:   now.UTC(),
		}), nil
	}))
}

// List returns every application, most recently changed first, and the ones due for a follow-up.
func (t *Tracker) List() View {
	apps := t.store.All()
	slices.SortFunc(apps, func(a, b Application) int {
		return cmp.Or(b.UpdatedAt.Compare(a.UpdatedAt), cmp.Compare(a.ID, b.ID))
	})
	today := today(t.now())
	return View{Today: today, Due: buildDue(apps, today), Apps: apps}
}

// index is the position of application id in apps, or -1.
func index(apps []Application, id string) int {
	return slices.IndexFunc(apps, func(a Application) bool { return a.ID == id })
}

// change runs fn on application id and saves the result. If fn leaves the application as it was,
// nothing is written and it keeps its place in the list.
func (t *Tracker) change(id string, fn func(a *Application, today string)) error {
	now := t.now()
	return saveErr(t.store.Mutate(func(apps []Application) ([]Application, error) {
		i := index(apps, id)
		if i < 0 {
			return nil, ErrNotFound
		}
		before := apps[i]
		fn(&apps[i], today(now))
		if apps[i] == before {
			return nil, store.ErrNoChange
		}
		apps[i].UpdatedAt = now.UTC()
		return apps, nil
	}))
}

// saveErr turns the store's save failure into ErrSave, so callers don't need to know the store.
func saveErr(err error) error {
	var se *store.SaveError
	if errors.As(err, &se) {
		return fmt.Errorf("%w: %v", ErrSave, se.Err)
	}
	return err
}
