package tracker_test

import (
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

func TestFollowUpOnCreate(t *testing.T) {
	for stage, want := range map[string]string{
		"Applied": "2028-02-29", "Screening": "2028-02-29", "Interviewing": "2028-02-29", "Offer": "2028-02-29",
		"Saved": "", "Rejected": "", "Withdrawn": "",
	} {
		name := "TC-M1-10 " + stage
		if want == "" {
			name = "TC-M1-11 " + stage
		}
		t.Run(name, func(t *testing.T) {
			tr, _ := trackertest.New(t, "2028-02-22", nil)
			err := tr.Create(tracker.Input{ID: tracker.NewID(), Company: "Acme", JobTitle: "Engineer", Stage: stage})
			if err != nil {
				t.Fatal(err)
			}
			applied := "2028-02-22" // TC-M5-11
			if want == "" {
				applied = "" // TC-M5-12
			}
			if a := tr.List().Apps[0]; a.FollowUp != want || a.Stage != stage || a.DateApplied != applied {
				t.Errorf("stage %q, follow-up %q, applied %q; want %q, %q, %q", a.Stage, a.FollowUp, a.DateApplied, stage, want, applied)
			}
		})
	}
}

func TestCreateKeepsDateApplied(t *testing.T) { // TC-M5-13
	tr, _ := trackertest.New(t, day, nil)
	if err := tr.Create(tracker.Input{ID: tracker.NewID(), Company: "Acme", JobTitle: "Engineer", DateApplied: "2026-12-01"}); err != nil {
		t.Fatal(err)
	}
	if got := tr.List().Apps[0].DateApplied; got != "2026-12-01" {
		t.Errorf("date applied %s", got)
	}
}

func TestListOrder(t *testing.T) { // TC-M1-12
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	rec := func(id string, updated time.Time) store.Application {
		return store.Application{ID: id + "0000000000000000000000000000000", Stage: "Applied", UpdatedAt: updated}
	}
	tr, _ := trackertest.New(t, day, []store.Application{
		rec("c", at), rec("a", at.Add(time.Hour)), rec("d", at.Add(2*time.Hour)), rec("b", at),
	})
	var got string
	for _, a := range tr.List().Apps {
		got += a.ID[:1]
	}
	if got != "dabc" { // newest first, ties by id
		t.Errorf("order %s, want dabc", got)
	}
}

func TestCreateTwice(t *testing.T) { // TC-M1-19
	tr, _ := trackertest.New(t, day, nil)
	in := tracker.Input{ID: tracker.NewID(), Company: "Acme", JobTitle: "Engineer"}
	for range 2 {
		if err := tr.Create(in); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(tr.List().Apps); n != 1 {
		t.Errorf("%d records, want 1", n)
	}
}

func TestIDs(t *testing.T) { // M1-T05
	if a, b := tracker.NewID(), tracker.NewID(); !tracker.ValidID(a) || a == b {
		t.Errorf("ids %q and %q", a, b)
	}
	for _, id := range []string{"", "0123456789ABCDEF0123456789ABCDEF", "0123456789abcdef0123456789abcde", "0123456789abcdef0123456789abcdeg"} {
		if tracker.ValidID(id) {
			t.Errorf("%q accepted", id)
		}
	}
}
