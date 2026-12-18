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

func id(n string) string { return strings.Repeat("0", 31) + n }

func TestChangeStage(t *testing.T) {
	const moveDay, reset = "2028-02-22", "2028-02-29"
	for _, c := range []struct{ name, from, applied, followUp, to, want, wantApplied string }{
		{"TC-M2-05 Saved to Applied", "Saved", "", "", "Applied", reset, moveDay},
		{"TC-M2-05 Saved to Screening", "Saved", "", "", "Screening", reset, moveDay},
		{"TC-M2-05, TC-M5-11 Saved to Interviewing", "Saved", "", "", "Interviewing", reset, moveDay},
		{"TC-M2-05 Saved to Offer", "Saved", "", "", "Offer", reset, moveDay},
		{"TC-M2-05 earlier date replaced", "Applied", "2028-01-25", "2028-02-01", "Screening", reset, "2028-01-25"},
		{"TC-M2-02 out of Rejected", "Rejected", "", "", "Offer", reset, moveDay},
		{"TC-M5-13 date applied kept", "Applied", "2027-12-01", "2028-02-01", "Offer", reset, "2027-12-01"},
		{"TC-M2-06 Rejected clears", "Applied", "", "2028-02-19", "Rejected", "", ""},
		{"TC-M2-06 Withdrawn clears", "Applied", "", "2028-02-19", "Withdrawn", "", ""},
		{"TC-M2-06 Saved clears", "Applied", "2028-02-12", "2028-02-19", "Saved", "", "2028-02-12"},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := time.Date(2028, 2, 1, 9, 0, 0, 0, time.UTC)
			moved := store.Application{ID: id("1"), Company: "Acme", JobTitle: "Engineer", Notes: "n", JobURL: "https://a.example",
				DateApplied: c.applied, Stage: c.from, FollowUp: c.followUp, UpdatedAt: old}
			other := store.Application{ID: id("2"), Company: "Other", JobTitle: "Tester", Stage: "Applied", FollowUp: "2028-02-10", UpdatedAt: old}
			tr, path := trackertest.New(t, moveDay, []store.Application{moved, other})
			if err := tr.ChangeStage(moved.ID, c.to); err != nil {
				t.Fatal(err)
			}
			moved.Stage, moved.FollowUp, moved.DateApplied, moved.UpdatedAt = c.to, c.want, c.wantApplied, trackertest.At(moveDay)().UTC()
			s, err := store.Open(path, tracker.CheckStored)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := s.All(), []store.Application{moved, other}; !reflect.DeepEqual(got, want) {
				t.Errorf("stored\n%+v\nwant\n%+v", got, want)
			}
		})
	}
}

func TestChangeStageRefused(t *testing.T) {
	seed := []store.Application{{ID: id("1"), Company: "Acme", Stage: "Interviewing", FollowUp: "2026-12-30"}}
	var invalid *tracker.ValidationError
	for _, c := range []struct {
		name, id, stage string
		ok              func(error) bool
	}{
		{"TC-M2-03 unknown stage", id("1"), "Foo", func(err error) bool { return errors.As(err, &invalid) && invalid.Msg == "Unknown stage: Foo" }},
		{"TC-M2-03 stage in another case", id("1"), "offer", func(err error) bool { return errors.As(err, &invalid) }},
		{"TC-M2-04 id not stored", id("9"), "Offer", func(err error) bool { return errors.Is(err, tracker.ErrNotFound) }},
		{"TC-M2-07 same stage", id("1"), "Interviewing", func(err error) bool { return err == nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, path := trackertest.New(t, day, seed)
			before := tr.List()
			b, _ := os.ReadFile(path)
			if err := tr.ChangeStage(c.id, c.stage); !c.ok(err) {
				t.Errorf("error %v", err)
			}
			after, _ := os.ReadFile(path)
			if !reflect.DeepEqual(tr.List(), before) || string(after) != string(b) { // TC-M2-08
				t.Error("something changed")
			}
		})
	}
}

func TestChangeStageSaveFails(t *testing.T) { // M2-T04
	tr, path := trackertest.New(t, day, []store.Application{{ID: id("1"), Stage: "Applied", FollowUp: "2026-12-14"}})
	before := tr.List()
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if err := tr.ChangeStage(id("1"), "Rejected"); !errors.Is(err, tracker.ErrSave) {
		t.Errorf("error %v, want ErrSave", err)
	}
	if !reflect.DeepEqual(tr.List(), before) {
		t.Error("the list changed after a failed save")
	}
}
