package web

import (
	"net/url"
	"strings"
	"testing"

	"jobtrack/internal/store"
)

func TestMarkDone(t *testing.T) {
	applied := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-15"})
	rejected := record("2", store.Application{Company: "Beta", Stage: "Rejected", FollowUp: "2026-12-16"})
	for _, c := range []struct {
		name string
		app  store.Application
		want string
	}{
		{"TC-M5-01 Applied", applied, "2026-12-24"},
		{"TC-M5-02 Rejected", rejected, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, path := newServer(t, day, []store.Application{c.app})
			if _, body := get(t, srv.URL); !strings.Contains(dueSection(t, body), c.app.Company) {
				t.Fatal("not due before")
			}
			status, location, _ := post(t, appURL(srv.URL, c.app.ID, "/done"), nil, nil)
			if status != 303 || location != "/" {
				t.Fatalf("status %d to %q, want 303 to /", status, location)
			}
			if got := stored(t, path)[0].FollowUp; got != c.want {
				t.Errorf("follow-up %q, want %q", got, c.want)
			}
			if _, body := get(t, srv.URL+location); strings.Contains(dueSection(t, body), c.app.Company) { // TC-M5-04
				t.Error("still in the due list")
			}
		})
	}
}

func TestMarkDoneRefused(t *testing.T) {
	app := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-15"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	for _, id := range []string{strings.Repeat("a", 32), "x"} { // TC-M5-03
		status, _, body := post(t, appURL(srv.URL, id, "/done"), nil, nil)
		if status != 404 || errorText(body) != "Application not found" || !strings.Contains(dueSection(t, body), "Acme") {
			t.Errorf("%s: status %d, %q, or no list", id, status, errorText(body))
		}
	}
	readOnly(t, path) // M5-T02
	status, _, body := post(t, appURL(srv.URL, app.ID, "/done"), url.Values{"filter": {"Applied"}}, nil)
	if status != 500 || errorText(body) != "Could not save your change" || !strings.Contains(dueSection(t, body), "Acme") {
		t.Errorf("status %d, %q, or no longer due", status, errorText(body))
	}
	if readFile(t, path) != before {
		t.Error("the file changed")
	}
}
