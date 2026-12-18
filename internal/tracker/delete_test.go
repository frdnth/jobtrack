package tracker_test

import (
	"errors"
	"testing"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

func TestDelete(t *testing.T) { // TC-M3-11, TC-M3-13
	tr, path := trackertest.New(t, day, []store.Application{edited, untouched})
	if err := tr.Delete(edited.ID); err != nil {
		t.Fatal(err)
	}
	checkStored(t, path, untouched)
	if err := tr.Delete(edited.ID); !errors.Is(err, tracker.ErrNotFound) {
		t.Errorf("second delete: %v, want ErrNotFound", err)
	}
	if err := tr.Delete(untouched.ID); err != nil { // the last one
		t.Fatal(err)
	}
	checkStored(t, path, []store.Application{}...)
	if n := len(tr.List().Apps); n != 0 {
		t.Errorf("%d listed after deleting all", n)
	}
}
