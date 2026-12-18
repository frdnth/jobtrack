package web

import (
	"crypto/sha256"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
)

// dueSection is the page from the due heading to the next one.
func dueSection(t testing.TB, body string) string {
	t.Helper()
	_, rest, ok := strings.Cut(body, `<h2 id="due-heading">Follow-ups due</h2>`)
	section, _, ok2 := strings.Cut(rest, "<h2")
	if !ok || !ok2 {
		t.Fatalf("no due section:\n%s", body)
	}
	return section
}

func stored(t testing.TB, path string) []store.Application {
	t.Helper()
	s, err := store.Open(path, tracker.CheckStored)
	if err != nil {
		t.Fatal(err)
	}
	return s.All()
}

func stageURL(base string, a store.Application) string {
	return base + "/applications/" + a.ID + "/stage"
}

func TestStageSelects(t *testing.T) { // TC-M2-01
	saved := record("1", store.Application{Company: "A & B", Stage: "Saved"})
	offer := record("2", store.Application{Company: "Offered", Stage: "Offer"})
	srv, _ := newServer(t, day, []store.Application{saved, offer})
	_, body := get(t, srv.URL)
	want := []string{"Saved", "Applied", "Screening", "Interviewing", "Offer", "Rejected", "Withdrawn"}
	for id, selected := range map[string]string{"stage": "Applied", "stage-" + saved.ID: "Saved", "stage-" + offer.ID: "Offer"} {
		_, sel, _ := strings.Cut(body, `<select id="`+id+`" name="stage">`)
		sel, _, _ = strings.Cut(sel, "</select>")
		var got []string
		for _, m := range regexp.MustCompile(`<option( selected)?>([^<]*)</option>`).FindAllStringSubmatch(sel, -1) {
			got = append(got, m[2])
			if (m[1] != "") != (m[2] == selected) {
				t.Errorf("#%s: option %s selected = %v", id, m[2], m[1] != "")
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("#%s offers %q", id, got)
		}
	}
	if !strings.Contains(body, `Change stage<span class="sr-only"> of A &amp; B</span></button>`) {
		t.Error("the button doesn't name its company")
	}
}

func TestChangeStage(t *testing.T) { // TC-M2-02
	applied := record("1", store.Application{Company: "Acme"})
	rejected := record("2", store.Application{Company: "Beta", Stage: "Rejected"})
	srv, _ := newServer(t, day, []store.Application{applied, rejected})
	for _, c := range []struct {
		app store.Application
		to  string
	}{{applied, "Interviewing"}, {rejected, "Offer"}} {
		status, location, _ := post(t, stageURL(srv.URL, c.app), url.Values{"stage": {c.to}}, nil)
		if status != 303 || location != "/" {
			t.Fatalf("status %d to %q, want 303 to /", status, location)
		}
		_, body := get(t, srv.URL+location)
		if row := regexp.MustCompile(`<td>` + c.app.Company + `</td>\n<td></td>\n<td>` + c.to + `</td>\n<td>2026-12-17</td>\n<td>2026-12-24</td>`); !row.MatchString(body) {
			t.Errorf("%s is not listed in %s with today as date applied and a new follow-up date", c.app.Company, c.to)
		}
	}
}

func TestChangeStageRefused(t *testing.T) { // TC-M2-08 for each
	app := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-14"})
	other := record("2", store.Application{Company: "Beta", FollowUp: "2026-12-30"})
	for _, c := range []struct {
		name, id, stage string
		status          int
		want            string
	}{
		{"TC-M2-03 unknown stage", app.ID, "Foo", 422, "Unknown stage: Foo"},
		{"TC-M2-03 markup as stage", app.ID, "<b>", 422, "Unknown stage: <b>"},
		{"TC-M2-03 no stage", app.ID, "", 422, "Unknown stage: "},
		{"TC-M2-04 id not stored", strings.Repeat("a", 32), "Offer", 404, "Application not found"},
		{"TC-M2-04 malformed id", "x", "Offer", 404, "Application not found"},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, path := newServer(t, day, []store.Application{app, other})
			before := readFile(t, path)
			status, _, body := post(t, srv.URL+"/applications/"+c.id+"/stage", url.Values{"stage": {c.stage}}, nil)
			if status != c.status || errorText(body) != c.want {
				t.Errorf("status %d, %q; want %d, %q", status, errorText(body), c.status, c.want)
			}
			if !strings.Contains(dueSection(t, body), "<td>Acme</td>") || !strings.Contains(body, "<td>Beta</td>") {
				t.Error("the page doesn't list the applications")
			}
			if readFile(t, path) != before {
				t.Error("the file changed")
			}
		})
	}
}

func TestSameStage(t *testing.T) { // TC-M2-07
	app := record("1", store.Application{Company: "Acme", Stage: "Interviewing", FollowUp: "2026-12-30"})
	srv, path := newServer(t, day, []store.Application{app})
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(readFile(t, path)))
	if status, _, _ := post(t, stageURL(srv.URL, app), url.Values{"stage": {"Interviewing"}}, nil); status != 303 {
		t.Errorf("status %d, want 303", status)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) || sha256.Sum256([]byte(readFile(t, path))) != sum {
		t.Error("the file was rewritten")
	}
	if got := stored(t, path)[0].FollowUp; got != "2026-12-30" {
		t.Errorf("follow-up %s", got)
	}
}

func TestDueList(t *testing.T) {
	srv, _ := newServer(t, day, []store.Application{
		record("1", store.Application{Company: "Tomorrow", FollowUp: "2026-12-18"}),
		record("2", store.Application{Company: "Today", JobTitle: "Tester", Stage: "Offer", FollowUp: "2026-12-17"}),
		record("3", store.Application{Company: "Nodate"}),
		record("4", store.Application{Company: "Yesterday", JobTitle: "<i>Dev</i>", JobURL: "https://y.example", FollowUp: "2026-12-16"}),
		record("5", store.Application{Company: "Older", JobTitle: "Analyst", FollowUp: "2026-12-15"}),
	})
	_, body := get(t, srv.URL)
	_, rows, _ := strings.Cut(dueSection(t, body), "<tbody>\n")
	rows, _, _ = strings.Cut(rows, "</tbody>")
	done := func(n, company string) string {
		return `<td><form method="post" action="/applications/` + strings.Repeat("0", 31) + n + `/done">
<input type="hidden" name="filter" value="">
<button type="submit">Mark done<span class="sr-only"> ` + company + `</span></button>
</form></td>
`
	}
	// TC-M2-09 and TC-M2-10
	want := `<tr>
<td>Older</td>
<td>Analyst</td>
<td>Applied</td>
<td>2026-12-15 <span class="overdue">Overdue by 2 days</span></td>
` + done("5", "Older") + `</tr>
<tr>
<td><a href="https://y.example" target="_blank" rel="noopener noreferrer">Yesterday</a></td>
<td>&lt;i&gt;Dev&lt;/i&gt;</td>
<td>Applied</td>
<td>2026-12-16 <span class="overdue">Overdue by 1 day</span></td>
` + done("4", "Yesterday") + `</tr>
<tr>
<td>Today</td>
<td>Tester</td>
<td>Offer</td>
<td>2026-12-17</td>
` + done("2", "Today") + `</tr>
`
	if rows != want {
		t.Errorf("due rows\n%s\nwant\n%s", rows, want)
	}
}

func TestNothingDue(t *testing.T) { // TC-M2-11
	srv, _ := newServer(t, day, []store.Application{record("1", store.Application{Company: "Acme", FollowUp: "2026-12-18"})})
	_, body := get(t, srv.URL)
	if s := dueSection(t, body); !strings.Contains(s, "<p>No follow-ups due</p>") || strings.Contains(s, "<table") {
		t.Errorf("due section:\n%s", s)
	}
}

func TestRejectedLeavesDueList(t *testing.T) { // TC-M2-06, TC-M2-12
	app := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-14"})
	srv, path := newServer(t, day, []store.Application{app})
	_, body := get(t, srv.URL)
	if s := dueSection(t, body); !strings.Contains(s, "Acme") || !strings.Contains(s, "Overdue by 3 days") {
		t.Fatalf("not due before the move:\n%s", s)
	}
	_, location, _ := post(t, stageURL(srv.URL, app), url.Values{"stage": {"Rejected"}}, nil)
	_, body = get(t, srv.URL+location)
	if strings.Contains(dueSection(t, body), "Acme") || !strings.Contains(body, "<td>Acme</td>") {
		t.Error("Acme should have left the due list only")
	}
	if got := stored(t, path)[0].FollowUp; got != "" {
		t.Errorf("follow-up %q, want none", got)
	}
}

func TestChangeStageSaveFails(t *testing.T) { // M2-T04
	app := record("1", store.Application{Company: "Acme", FollowUp: "2026-12-14"})
	srv, path := newServer(t, day, []store.Application{app})
	readOnly(t, path)
	status, _, body := post(t, stageURL(srv.URL, app), url.Values{"stage": {"Rejected"}}, nil)
	if status != 500 || errorText(body) != "Could not save your change" {
		t.Errorf("status %d, %q", status, errorText(body))
	}
	if !strings.Contains(dueSection(t, body), "<td>Applied</td>") {
		t.Error("the page shows a change that was not saved")
	}
}

func TestChangeStageBodyCap(t *testing.T) { // M2-T04
	app := record("1", store.Application{Company: "Acme"})
	srv, path := newServer(t, day, []store.Application{app})
	before := readFile(t, path)
	form := url.Values{"stage": {"Offer"}, "pad": {strings.Repeat("x", maxBodyBytes)}}
	status, _, body := post(t, stageURL(srv.URL, app), form, nil)
	if status != 413 || errorText(body) != "Request too large" || readFile(t, path) != before {
		t.Errorf("status %d, %q, or the file changed", status, errorText(body))
	}
}
