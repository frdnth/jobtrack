package tracker_test

import (
	"errors"
	"os"
	"testing"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

func TestMarkDone(t *testing.T) {
	for stage, want := range map[string]string{
		"Applied": "2026-12-24", "Screening": "2026-12-24", "Interviewing": "2026-12-24", "Offer": "2026-12-24", // TC-M5-01
		"Saved": "", "Rejected": "", "Withdrawn": "", // TC-M5-02
	} {
		t.Run(stage, func(t *testing.T) {
			app := store.Application{ID: id("1"), Company: "Acme", Stage: stage, FollowUp: "2026-12-15"}
			tr, path := trackertest.New(t, day, []store.Application{app, untouched})
			if err := tr.MarkDone(app.ID); err != nil {
				t.Fatal(err)
			}
			app.FollowUp, app.UpdatedAt = want, trackertest.At(day)().UTC() // the date applied stays empty
			checkStored(t, path, app, untouched)
			if due := tr.List().Due; len(due) != 0 {
				t.Errorf("still due: %+v", due)
			}
			// Once more on the same day changes nothing.
			old, _ := os.Stat(path)
			if err := tr.MarkDone(app.ID); err != nil {
				t.Fatal(err)
			}
			if now, _ := os.Stat(path); !os.SameFile(old, now) {
				t.Error("the second time wrote the file")
			}
		})
	}
	tr, _ := trackertest.New(t, day, []store.Application{untouched})
	if err := tr.MarkDone(id("9")); !errors.Is(err, tracker.ErrNotFound) { // TC-M5-03
		t.Errorf("error %v, want ErrNotFound", err)
	}
}
