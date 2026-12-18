package tracker_test

import (
	"errors"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

func TestListStage(t *testing.T) { // M5-T04
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	tr, _ := trackertest.New(t, day, []store.Application{
		{ID: id("1"), Stage: "Offer", UpdatedAt: at},
		{ID: id("2"), Stage: "Applied", FollowUp: "2026-12-15", UpdatedAt: at.Add(time.Hour)},
		{ID: id("3"), Stage: "Offer", UpdatedAt: at.Add(2 * time.Hour)},
	})
	for _, c := range []struct{ stage, filter, want, err string }{
		{"Offer", "Offer", "31", ""},
		{"Applied", "Applied", "2", ""},
		{"Saved", "Saved", "", ""},
		{"", "", "321", ""},
		{"Foo", "", "321", "Unknown stage: Foo"},
		{"offer", "", "321", "Unknown stage: offer"},
	} {
		v, err := tr.ListStage(c.stage)
		var got, msg string
		for _, a := range v.Apps {
			got += a.ID[31:]
		}
		var invalid *tracker.ValidationError
		if errors.As(err, &invalid) {
			msg = invalid.Msg
		}
		if got != c.want || v.Filter != c.filter || msg != c.err || (err == nil) != (c.err == "") {
			t.Errorf("%q: listed %q with filter %q, error %v", c.stage, got, v.Filter, err)
		}
		if len(v.Due) != 1 || v.Due[0].ID != id("2") { // AC-010.4
			t.Errorf("%q: due %+v", c.stage, v.Due)
		}
	}
	if n := len(tr.List().Apps); n != 3 {
		t.Errorf("%d applications after filtering, want 3", n)
	}
}
