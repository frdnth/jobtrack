package web

import (
	"net/url"
	"strings"
	"testing"

	"jobtrack/internal/store"
)

func appURL(base, id, page string) string { return base + "/applications/" + id + page }

// detailsForm is a valid details form with the given fields changed.
func detailsForm(changed map[string]string) url.Values {
	f := addForm(changed)
	f.Del("id")
	return f
}

func TestEditPage(t *testing.T) { // M3-T04
	app := record("1", store.Application{Company: "A & B", JobTitle: `"Dev"`, JobURL: "https://a.example/?a=1&b=2",
		DateApplied: "2026-12-10", Notes: "\n<b>hi</b>", Stage: "Offer", FollowUp: "2026-12-30"})
	srv, _ := newServer(t, day, []store.Application{app})
	_, body := get(t, srv.URL)
	for _, link := range []string{`<a href="/applications/` + app.ID + `/edit">Edit<span class="sr-only"> A &amp; B</span></a>`,
		`<a href="/applications/` + app.ID + `/delete">Delete<span class="sr-only"> A &amp; B</span></a>`} {
		if !strings.Contains(body, link) {
			t.Errorf("the list has no %s", link)
		}
	}
	status, body := get(t, appURL(srv.URL, app.ID, "/edit"))
	if status != 200 || errorText(body) != "" {
		t.Errorf("status %d, error %q", status, errorText(body))
	}
	for _, want := range []string{
		"<p>Stage: Offer</p>",
		`action="/applications/` + app.ID + `"`, `action="/applications/` + app.ID + `/follow-up"`,
		`name="company" value="A &amp; B"`, `name="job_title" value="&#34;Dev&#34;"`, `name="job_url" value="https://a.example/?a=1&amp;b=2"`,
		`name="date_applied" value="2026-12-10"`, ">\n\n&lt;b&gt;hi&lt;/b&gt;</textarea>",
		`<label for="follow_up">Follow-up date (YYYY-MM-DD, empty to clear)</label>`, `name="follow_up" value="2026-12-30"`,
		`<a href="/">Back to the list</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the edit page has no %s", want)
		}
	}
	if strings.Contains(body, `name="stage"`) {
		t.Error("the edit page offers a stage")
	}
}

func TestUpdate(t *testing.T) { // TC-M3-01
	app := record("1", store.Application{Company: "Acme", JobTitle: "Engineer", Stage: "Screening", FollowUp: "2026-12-30"})
	srv, path := newServer(t, day, []store.Application{app})
	status, location, _ := post(t, appURL(srv.URL, app.ID, ""), detailsForm(map[string]string{"company": "Acme Ltd", "stage": "Offer"}), nil)
	if status != 303 || location != "/" {
		t.Fatalf("status %d to %q, want 303 to /", status, location)
	}
	_, body := get(t, srv.URL+location)
	if !strings.Contains(body, "<td>Acme Ltd</td>\n<td>Engineer</td>\n<td>Screening</td>\n<td>-</td>\n<td>2026-12-30</td>") {
		t.Errorf("not listed with the new name, same stage and follow-up:\n%s", body)
	}
	if apps := stored(t, path); len(apps) != 1 || apps[0].Company != "Acme Ltd" {
		t.Errorf("stored %+v", apps)
	}
}

func TestUpdateInvalid(t *testing.T) { // TC-M3-02
	const dateMsg = "Date applied must be a valid date, today or earlier"
	for _, c := range []struct{ name, field, value, want string }{
		{"no company", "company", "", "Company is required"},
		{"no job title", "job_title", " ", "Job title is required"},
		{"long title", "job_title", strings.Repeat("x", 201), "Job title is too long; the limit is 200 characters"},
		{"URL scheme", "job_url", "ftp://x", "Job URL must start with http:// or https://"},
		{"tomorrow", "date_applied", "2026-12-18", dateMsg},
	} {
		t.Run(c.name, func(t *testing.T) {
			app := record("1", store.Application{Company: "Stored", JobTitle: "Stored", FollowUp: "2026-12-30"})
			srv, path := newServer(t, day, []store.Application{app})
			before := readFile(t, path)
			form := detailsForm(map[string]string{"company": "Typed company", "job_title": "Typed title", "notes": "Typed notes"})
			form.Set(c.field, c.value)
			status, _, body := post(t, appURL(srv.URL, app.ID, ""), form, nil)
			if status != 422 || errorText(body) != c.want {
				t.Errorf("status %d, %q; want 422, %q", status, errorText(body), c.want)
			}
			for field, kept := range map[string]string{"company": `value="Typed company"`, "job_title": `value="Typed title"`, "notes": "Typed notes</textarea>"} {
				if field != c.field && !strings.Contains(body, kept) {
					t.Errorf("the form lost %s", field)
				}
			}
			if !strings.Contains(body, "<h2>Edit application</h2>") || !strings.Contains(body, `value="`+c.value+`"`) ||
				!strings.Contains(body, `name="follow_up" value="2026-12-30"`) {
				t.Error("not the edit page with what was typed")
			}
			if readFile(t, path) != before {
				t.Error("the file changed")
			}
		})
	}
}

func TestSetFollowUp(t *testing.T) {
	active := record("1", store.Application{Company: "Acme", JobTitle: "Engineer"})
	rejected := record("2", store.Application{Company: "Beta", Stage: "Rejected"})
	overdue := record("3", store.Application{Company: "Gamma", FollowUp: "2026-12-14"})
	srv, _ := newServer(t, day, []store.Application{active, rejected, overdue})
	set := func(app store.Application, date string) (due, body string) {
		t.Helper()
		status, location, _ := post(t, appURL(srv.URL, app.ID, "/follow-up"), url.Values{"follow_up": {date}}, nil)
		if status != 303 || location != "/" {
			t.Fatalf("status %d to %q, want 303 to /", status, location)
		}
		_, body = get(t, srv.URL+location)
		return dueSection(t, body), body
	}
	t.Run("TC-M3-04 set by hand", func(t *testing.T) {
		if due, body := set(active, "2030-01-15"); !strings.Contains(body, "<td>2030-01-15</td>") || strings.Contains(due, "Acme") {
			t.Error("2030-01-15 is not listed, or is due")
		}
	})
	t.Run("TC-M3-05 cleared", func(t *testing.T) {
		if due, body := set(overdue, ""); strings.Contains(due, "Gamma") || strings.Contains(body, "2026-12-14") {
			t.Error("the date is still there")
		}
	})
	t.Run("TC-M3-08 Rejected keeps it", func(t *testing.T) {
		if due, _ := set(rejected, "2026-12-16"); !strings.Contains(due, "<td>Beta</td>\n<td></td>\n<td>Rejected</td>\n<td>2026-12-16 <span class=\"overdue\">Overdue by 1 day</span></td>") {
			t.Errorf("due:\n%s", due)
		}
	})
	t.Run("TC-M3-09 due list follows", func(t *testing.T) {
		if due, _ := set(active, "2026-12-16"); !strings.Contains(due, "Acme") {
			t.Error("not due after setting yesterday")
		}
		_, location, _ := post(t, appURL(srv.URL, active.ID, "/delete"), nil, nil)
		if _, body := get(t, srv.URL+location); strings.Contains(dueSection(t, body), "Acme") {
			t.Error("still due after deleting it")
		}
	})
}

func TestSetFollowUpInvalid(t *testing.T) { // TC-M3-06
	for _, date := range []string{"2026-02-30", "tomorrow"} {
		app := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-30"})
		srv, path := newServer(t, day, []store.Application{app})
		before := readFile(t, path)
		status, _, body := post(t, appURL(srv.URL, app.ID, "/follow-up"), url.Values{"follow_up": {date}}, nil)
		if status != 422 || errorText(body) != "Follow-up date must be a valid date (YYYY-MM-DD)" {
			t.Errorf("%s: status %d, %q", date, status, errorText(body))
		}
		if !strings.Contains(body, `name="follow_up" value="2026-12-30"`) || !strings.Contains(body, `name="company" value="Acme"`) || readFile(t, path) != before {
			t.Errorf("%s: the page or the file lost the stored values", date)
		}
	}
}

// Every page and form of an application that is not stored ends on the refreshed list.
func TestEditNotFound(t *testing.T) {
	app := record("1", store.Application{Company: "Acme"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	check := func(name string, status int, body string) {
		if status != 404 || errorText(body) != "Application not found" || !strings.Contains(body, "<td>Acme</td>") {
			t.Errorf("%s: status %d, %q, or no list", name, status, errorText(body))
		}
	}
	for _, id := range []string{strings.Repeat("a", 32), "x"} {
		for _, page := range []string{"/edit", "/delete"} { // M3-T04, M3-T07
			status, body := get(t, appURL(srv.URL, id, page))
			check("GET "+id+page, status, body)
		}
		for name, p := range map[string]struct {
			page string
			form url.Values
		}{
			"TC-M3-03":                  {"", detailsForm(nil)},
			"TC-M3-03 with bad input":   {"", nil},
			"TC-M3-07":                  {"/follow-up", url.Values{"follow_up": {"2030-01-15"}}},
			"TC-M3-07 with a bad date":  {"/follow-up", url.Values{"follow_up": {"x"}}},
			"TC-M3-13 never was stored": {"/delete", nil},
		} {
			status, _, body := post(t, appURL(srv.URL, id, p.page), p.form, nil)
			check(name+" "+id, status, body)
		}
	}
	if readFile(t, path) != before {
		t.Error("the file changed")
	}
}

func TestEditSaveFails(t *testing.T) { // M3-T05, M3-T06
	app := record("1", store.Application{Company: "Acme", JobTitle: "Engineer", FollowUp: "2026-12-30"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	readOnly(t, path)
	for page, form := range map[string]url.Values{
		"": detailsForm(map[string]string{"company": "Typed"}), "/follow-up": {"follow_up": {"2030-01-15"}},
	} {
		status, _, body := post(t, appURL(srv.URL, app.ID, page), form, nil)
		if status != 500 || errorText(body) != "Could not save your change" {
			t.Errorf("%q: status %d, %q", page, status, errorText(body))
		}
		if !strings.Contains(body, `name="company" value="Acme"`) || !strings.Contains(body, `name="follow_up" value="2026-12-30"`) {
			t.Errorf("%q: not the edit page with the stored values", page)
		}
	}
	if readFile(t, path) != before {
		t.Error("the file changed")
	}
}

func TestEditBodyCap(t *testing.T) { // M3-T05, M3-T06, M3-T08
	app := record("1", store.Application{Company: "Acme"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	for _, page := range []string{"", "/follow-up", "/delete"} {
		form := detailsForm(map[string]string{"pad": strings.Repeat("x", maxBodyBytes)})
		if status, _, body := post(t, appURL(srv.URL, app.ID, page), form, nil); status != 413 || errorText(body) != "Request too large" {
			t.Errorf("%q: status %d, %q", page, status, errorText(body))
		}
	}
	if readFile(t, path) != before {
		t.Error("the file changed")
	}
}

func TestUpdateAtTheLimits(t *testing.T) { // TC-M3-16
	app := record("1", store.Application{Company: "Acme", JobTitle: "Engineer"})
	checkAtTheLimits(t, []store.Application{app}, "/applications/"+app.ID)
}

func TestUpdateLineBreaks(t *testing.T) { // TC-M3-17
	app := record("1", store.Application{Company: "Acme", JobTitle: "Engineer"})
	checkLineBreaks(t, []store.Application{app}, "/applications/"+app.ID)
}
