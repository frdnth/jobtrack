package web

import (
	"strings"
	"testing"

	"jobtrack/internal/store"
)

func TestDelete(t *testing.T) {
	app := record("1", store.Application{Company: "Acme", JobTitle: "Engineer", FollowUp: "2026-12-14"})
	other := record("2", store.Application{Company: "Beta", JobTitle: "<b>Dev</b>"})
	srv, path := newServer(t, day, []store.Application{app, other})
	before := readFile(t, path)

	t.Run("TC-M3-10 asks first", func(t *testing.T) {
		status, body := get(t, appURL(srv.URL, app.ID, "/delete"))
		if status != 200 || !strings.Contains(body, `<p id="confirm">Delete Acme, Engineer? This cannot be undone.</p>`) {
			t.Errorf("status %d:\n%s", status, body)
		}
		if !strings.Contains(body, `<form method="post" action="/applications/`+app.ID+`/delete"`) || !strings.Contains(body, `<button type="submit">Confirm</button>`) {
			t.Error("no Confirm button")
		}
		if _, body := get(t, appURL(srv.URL, other.ID, "/delete")); !strings.Contains(body, "Delete Beta, &lt;b&gt;Dev&lt;/b&gt;?") {
			t.Error("the job title is not escaped")
		}
	})
	t.Run("TC-M3-12 Cancel keeps it", func(t *testing.T) {
		_, body := get(t, appURL(srv.URL, app.ID, "/delete"))
		if !strings.Contains(body, `<a href="/">Cancel</a>`) {
			t.Error("no Cancel link to /")
		}
		if _, body := get(t, srv.URL+"/"); !strings.Contains(body, "<td>Acme</td>") || readFile(t, path) != before {
			t.Error("the application changed")
		}
	})
	t.Run("TC-M3-11 Confirm removes it", func(t *testing.T) {
		status, location, _ := post(t, appURL(srv.URL, app.ID, "/delete"), nil, nil)
		if status != 303 || location != "/" {
			t.Fatalf("status %d to %q, want 303 to /", status, location)
		}
		if _, body := get(t, srv.URL+location); strings.Contains(body, "Acme") || !strings.Contains(body, "<td>Beta</td>") {
			t.Error("Acme is still on the page, or Beta is not")
		}
		if apps := stored(t, path); len(apps) != 1 || apps[0].ID != other.ID {
			t.Errorf("stored %+v", apps)
		}
	})
	t.Run("TC-M3-13 already deleted", func(t *testing.T) {
		status, _, body := post(t, appURL(srv.URL, app.ID, "/delete"), nil, nil)
		if status != 404 || errorText(body) != "Application not found" || !strings.Contains(body, "<td>Beta</td>") {
			t.Errorf("status %d, %q, or no list", status, errorText(body))
		}
	})
}

func TestDeleteSaveFails(t *testing.T) { // TC-M3-14
	app := record("1", store.Application{Company: "Acme"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	readOnly(t, path)
	status, _, body := post(t, appURL(srv.URL, app.ID, "/delete"), nil, nil)
	if status != 500 || errorText(body) != "Could not save your change" {
		t.Errorf("status %d, %q", status, errorText(body))
	}
	if !strings.Contains(body, "<td>Acme</td>") || readFile(t, path) != before {
		t.Error("the application is gone after a failed save")
	}
}
