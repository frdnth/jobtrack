package web

import (
	"html"
	"net/url"
	"strings"
	"testing"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
)

// addForm is a valid add form with the given fields changed.
func addForm(changed map[string]string) url.Values {
	f := url.Values{"id": {tracker.NewID()}, "company": {"Acme"}, "job_title": {"Engineer"}}
	for k, v := range changed {
		f.Set(k, v)
	}
	return f
}

func TestCreate(t *testing.T) { // TC-M1-04, TC-M1-19
	srv, path := newServer(t, day, nil)
	form := addForm(map[string]string{"notes": "line one\r\nline two"})
	for range 2 { // the second post is the same form sent again
		if status, location, _ := post(t, srv.URL+"/applications", form, nil); status != 303 || location != "/" {
			t.Fatalf("status %d to %q, want 303 to /", status, location)
		}
	}
	_, body := get(t, srv.URL)
	for _, want := range []string{"<td>Acme</td>", "<td>Engineer<div class=\"notes\">line one\nline two</div></td>",
		"<td>Applied</td>", "<td>2026-12-24</td>"} {
		if !strings.Contains(body, want) {
			t.Errorf("list has no %q", want)
		}
	}
	if n := strings.Count(readFile(t, path), `"company"`); n != 1 {
		t.Errorf("%d records after posting the same form twice, want 1", n)
	}
}

func TestCreateInvalid(t *testing.T) {
	const dateMsg = "Date applied must be a valid date, today or earlier"
	for _, c := range []struct{ name, field, value, want string }{
		{"TC-M1-05 company only spaces", "company", "   ", "Company is required"},
		{"TC-M1-06 no job title", "job_title", "", "Job title is required"},
		{"TC-M1-07 company", "company", strings.Repeat("x", 201), "Company is too long; the limit is 200 characters"},
		{"TC-M1-07 job title", "job_title", strings.Repeat("x", 201), "Job title is too long; the limit is 200 characters"},
		{"TC-M1-07 job URL", "job_url", "https://" + strings.Repeat("x", 1993), "Job URL is too long; the limit is 2000 characters"},
		{"TC-M1-07 notes", "notes", strings.Repeat("x", 5001), "Notes is too long; the limit is 5000 characters"},
		{"TC-M1-08 job URL", "job_url", "ftp://example.com", "Job URL must start with http:// or https://"},
		{"TC-M1-09 no such day", "date_applied", "2026-02-30", dateMsg},
		{"TC-M1-09 other format", "date_applied", "17/12/2026", dateMsg},
		{"TC-M1-09 tomorrow", "date_applied", "2026-12-18", dateMsg},
		{"M1-T04 unknown stage", "stage", "<b>", "Unknown stage: <b>"},
		{"M1-T07 malformed id", "id", "x", "This form is not valid; reload the page and try again"},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, path := newServer(t, day, nil)
			before := readFile(t, path)
			form := addForm(map[string]string{"company": "Typed company", "job_title": "Typed title", "notes": "\nTyped notes"})
			form.Set(c.field, c.value)
			status, _, body := post(t, srv.URL+"/applications", form, nil)
			if status != 422 || errorText(body) != c.want {
				t.Errorf("status %d, %q; want 422, %q", status, errorText(body), c.want)
			}
			for field, kept := range map[string]string{
				"company": `value="Typed company"`, "job_title": `value="Typed title"`, "notes": ">\n\nTyped notes</textarea>"} {
				if field != c.field && !strings.Contains(body, kept) {
					t.Errorf("the form lost %s", field)
				}
			}
			if c.field == "id" && strings.Contains(body, `name="id" value="x"`) {
				t.Error("the form kept the malformed id")
			}
			if !strings.Contains(body, "<option selected>Applied</option>") {
				t.Error("Applied is not selected")
			}
			if readFile(t, path) != before {
				t.Error("the file changed")
			}
		})
	}
}

func TestCreateSaveFails(t *testing.T) { // TC-M1-18
	srv, path := newServer(t, day, nil)
	before := readFile(t, path)
	readOnly(t, path)
	status, _, body := post(t, srv.URL+"/applications", addForm(nil), nil)
	if status != 500 || errorText(body) != "Could not save your change" {
		t.Errorf("status %d, %q", status, errorText(body))
	}
	if !strings.Contains(body, `value="Acme"`) || !strings.Contains(body, `value="Engineer"`) {
		t.Error("the form lost what was typed")
	}
	if !strings.Contains(body, "No applications yet") || readFile(t, path) != before {
		t.Error("a record exists after a failed save")
	}
}

func TestCreateAtTheLimits(t *testing.T) { // TC-M1-25
	checkAtTheLimits(t, nil, "/applications")
}

// checkAtTheLimits posts every field at its limit, in 4-byte characters, and checks what is stored
// and listed. The app holds only that application afterwards.
func checkAtTheLimits(t *testing.T, seed []store.Application, action string) {
	t.Helper()
	e := func(n int) string { return strings.Repeat("\U0001F600", n) }
	want := map[string]string{"company": e(200), "job_title": e(200), "job_url": "https://" + e(1992), "notes": e(5000)}
	form := addForm(want)
	if n := len(form.Encode()); n <= 64<<10 || n >= maxBodyBytes {
		t.Fatalf("the body is %d bytes: it doesn't test the cap", n)
	}
	srv, path := newServer(t, day, seed)
	if status, _, body := post(t, srv.URL+action, form, nil); status != 303 {
		t.Fatalf("status %d, %q", status, errorText(body))
	}
	a := stored(t, path)[0]
	for field, got := range map[string]string{"company": a.Company, "job_title": a.JobTitle, "job_url": a.JobURL, "notes": a.Notes} {
		if got != want[field] {
			t.Errorf("stored %s differs from what was sent", field)
		}
	}
	_, body := get(t, srv.URL)
	_, rest, _ := strings.Cut(body, `<td><a href="`)
	href, rest, _ := strings.Cut(rest, `"`)
	if u, err := url.PathUnescape(html.UnescapeString(href)); err != nil || u != want["job_url"] {
		t.Error("the link differs from what was sent")
	}
	for _, w := range []string{">" + want["company"] + "</a>", "<td>" + want["job_title"] + "<", `<div class="notes">` + want["notes"] + "</div>"} {
		if !strings.Contains(rest, w) {
			t.Errorf("the list has no %.60s...", w)
		}
	}
}

func TestCreateLineBreaks(t *testing.T) { // TC-M1-26
	checkLineBreaks(t, nil, "/applications")
}

// checkLineBreaks posts notes just over and exactly at the limit: a CRLF is stored as LF and counts once.
// The app holds only that application afterwards.
func checkLineBreaks(t *testing.T, seed []store.Application, action string) {
	t.Helper()
	srv, path := newServer(t, day, seed)
	before := readFile(t, path)
	a := strings.Repeat("a", 2500)
	over := a + "\r\n" + a + "a"
	status, _, body := post(t, srv.URL+action, addForm(map[string]string{"notes": over}), nil)
	if status != 422 || errorText(body) != "Notes is too long; the limit is 5000 characters" || !strings.Contains(body, over+"</textarea>") {
		t.Errorf("5001 letters and a line break: status %d, %q, or the typed notes are gone", status, errorText(body))
	}
	if readFile(t, path) != before {
		t.Error("refused, but the file changed")
	}
	if status, _, body := post(t, srv.URL+action, addForm(map[string]string{"notes": a[1:] + "\r\n" + a}), nil); status != 303 {
		t.Fatalf("4999 letters and a line break: status %d, %q", status, errorText(body))
	}
	if stored(t, path)[0].Notes != a[1:]+"\n"+a {
		t.Error("the line break isn't stored as LF")
	}
}

func TestBodyCap(t *testing.T) { // M1-T07
	for _, c := range []struct{ size, want int }{{131072, 303}, {131073, 413}} {
		srv, path := newServer(t, day, nil)
		before := readFile(t, path)
		form := addForm(map[string]string{"pad": ""})
		form.Set("pad", strings.Repeat("x", c.size-len(form.Encode())))
		status, _, body := post(t, srv.URL+"/applications", form, nil)
		if status != c.want {
			t.Errorf("%d bytes: status %d, want %d", c.size, status, c.want)
		}
		if c.want == 413 && (errorText(body) != "Request too large" || readFile(t, path) != before) {
			t.Errorf("%d bytes: %q, or the file changed", c.size, errorText(body))
		}
	}
}
