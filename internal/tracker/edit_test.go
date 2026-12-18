package tracker_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

var (
	edited = store.Application{ID: id("1"), Company: "Acme", JobTitle: "Engineer", JobURL: "https://a.example",
		DateApplied: "2026-12-10", Notes: "a\nb", Stage: "Interviewing", FollowUp: "2026-12-30", UpdatedAt: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)}
	untouched = store.Application{ID: id("2"), Company: "Other", JobTitle: "Tester", Stage: "Rejected", UpdatedAt: edited.UpdatedAt}
)

func details(a store.Application) tracker.Input {
	return tracker.Input{Company: a.Company, JobTitle: a.JobTitle, JobURL: a.JobURL, DateApplied: a.DateApplied, Notes: a.Notes}
}

// checkStored compares the data file with want.
func checkStored(t *testing.T, path string, want ...store.Application) {
	t.Helper()
	s, err := store.Open(path, tracker.CheckStored)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.All(); !reflect.DeepEqual(got, want) {
		t.Errorf("stored\n%+v\nwant\n%+v", got, want)
	}
}

func TestUpdateDetails(t *testing.T) { // TC-M3-01
	for _, c := range []struct {
		name     string
		in, want store.Application
	}{
		{"every field", store.Application{Company: " Acme Ltd ", JobTitle: "Lead", JobURL: "http://b.example", DateApplied: "2026-12-17", Notes: "a\r\nb"},
			store.Application{Company: "Acme Ltd", JobTitle: "Lead", JobURL: "http://b.example", DateApplied: "2026-12-17", Notes: "a\nb"}},
		{"optional fields cleared", store.Application{Company: "Acme", JobTitle: "Engineer"}, store.Application{Company: "Acme", JobTitle: "Engineer"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, path := trackertest.New(t, day, []store.Application{edited, untouched})
			in := details(c.in)
			in.ID, in.Stage = id("2"), "Offer" // both ignored
			if err := tr.UpdateDetails(edited.ID, in); err != nil {
				t.Fatal(err)
			}
			want := c.want
			want.ID, want.Stage, want.FollowUp, want.UpdatedAt = edited.ID, edited.Stage, edited.FollowUp, trackertest.At(day)().UTC()
			checkStored(t, path, want, untouched)
		})
	}
}

func TestSetFollowUp(t *testing.T) {
	for _, c := range []struct{ name, id, value, want string }{
		{"TC-M3-04 future date", edited.ID, "2030-01-15", "2030-01-15"},
		{"TC-M3-04 spaces around it", edited.ID, " 2030-01-15 ", "2030-01-15"},
		{"TC-M3-05 cleared", edited.ID, "", ""},
		{"TC-M3-05 only spaces", edited.ID, "  ", ""},
		{"TC-M3-08 past date when Rejected", untouched.ID, "2026-12-16", "2026-12-16"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, path := trackertest.New(t, day, []store.Application{edited, untouched})
			if err := tr.SetFollowUp(c.id, c.value); err != nil {
				t.Fatal(err)
			}
			want := []store.Application{edited, untouched}
			for i := range want {
				if want[i].ID == c.id {
					want[i].FollowUp, want[i].UpdatedAt = c.want, trackertest.At(day)().UTC()
				}
			}
			checkStored(t, path, want...)
		})
	}
}

// Each of these leaves the file exactly as it was.
func TestEditWritesNothing(t *testing.T) {
	noCompany := details(edited)
	noCompany.Company = " "
	crlf := details(edited) // as a browser posts the edit page back
	crlf.Notes = "a\r\nb"
	const dateMsg = "Follow-up date must be a valid date (YYYY-MM-DD)"
	for _, c := range []struct {
		name string
		edit func(*tracker.Tracker) error
		want string // the error text, "" for none
	}{
		{"TC-M3-02 rule broken", func(t *tracker.Tracker) error { return t.UpdateDetails(edited.ID, noCompany) }, "Company is required"},
		{"TC-M3-03 details, id not stored", func(t *tracker.Tracker) error { return t.UpdateDetails(id("9"), details(edited)) }, "application not found"},
		{"TC-M3-06 no such day", func(t *tracker.Tracker) error { return t.SetFollowUp(edited.ID, "2026-02-30") }, dateMsg},
		{"TC-M3-06 not a date", func(t *tracker.Tracker) error { return t.SetFollowUp(edited.ID, "tomorrow") }, dateMsg},
		{"TC-M3-07 follow-up, id not stored", func(t *tracker.Tracker) error { return t.SetFollowUp(id("9"), "") }, "application not found"},
		{"M3-T01 same details", func(t *tracker.Tracker) error { return t.UpdateDetails(edited.ID, details(edited)) }, ""},
		{"M3-T01 CRLF notes unchanged", func(t *tracker.Tracker) error { return t.UpdateDetails(edited.ID, crlf) }, ""},
		{"M3-T02 same follow-up", func(t *tracker.Tracker) error { return t.SetFollowUp(edited.ID, edited.FollowUp) }, ""},
		{"TC-M3-13 delete, id not stored", func(t *tracker.Tracker) error { return t.Delete(id("9")) }, "application not found"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, path := trackertest.New(t, day, []store.Application{edited, untouched})
			before, _ := os.ReadFile(path)
			got := ""
			if err := c.edit(tr); err != nil {
				got = err.Error()
			}
			if got != c.want {
				t.Errorf("error %q, want %q", got, c.want)
			}
			if after, _ := os.ReadFile(path); string(after) != string(before) {
				t.Error("the file changed")
			}
		})
	}
}

func TestEditSaveFails(t *testing.T) { // M3-T01 to M3-T03
	tr, path := trackertest.New(t, day, []store.Application{edited, untouched})
	before := tr.List()
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	in := details(edited)
	in.Company = "New"
	for name, err := range map[string]error{
		"UpdateDetails": tr.UpdateDetails(edited.ID, in),
		"SetFollowUp":   tr.SetFollowUp(edited.ID, ""),
		"Delete":        tr.Delete(edited.ID),
	} {
		if !errors.Is(err, tracker.ErrSave) {
			t.Errorf("%s: error %v, want ErrSave", name, err)
		}
	}
	if !reflect.DeepEqual(tr.List(), before) {
		t.Error("the list changed after a failed save")
	}
}

func TestGet(t *testing.T) { // M3-T04
	tr, _ := trackertest.New(t, day, []store.Application{edited, untouched})
	if a, err := tr.Get(untouched.ID); err != nil || a != untouched {
		t.Errorf("%+v, %v", a, err)
	}
	for _, id := range []string{id("9"), "", "x", strings.ToUpper("a" + edited.ID[1:])} {
		if _, err := tr.Get(id); !errors.Is(err, tracker.ErrNotFound) {
			t.Errorf("Get(%q): %v, want ErrNotFound", id, err)
		}
	}
}
