package web

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"jobtrack/internal/store"
)

// listSection is the page from the list of all applications on.
func listSection(t testing.TB, body string) string {
	t.Helper()
	_, section, ok := strings.Cut(body, "<h2>All applications</h2>")
	if !ok {
		t.Fatalf("no list:\n%s", body)
	}
	return section
}

var filterApps = []store.Application{
	record("1", store.Application{Company: "Acme", FollowUp: "2026-12-15"}),
	record("2", store.Application{Company: "Beta", Stage: "Interviewing"}),
	record("3", store.Application{Company: "Gamma", Stage: "Offer"}),
}

func TestFilter(t *testing.T) {
	srv, _ := newServer(t, day, filterApps)
	for _, c := range []struct {
		name, query string
		status      int
		listed      string // companies, in any order
		selected    string // in the filter
		err         string
	}{
		{"TC-M5-05 one stage", "?stage=Interviewing", 200, "Beta", "Interviewing", ""},
		{"TC-M5-06 All stages", "?stage=", 200, "Acme Beta Gamma", "", ""},
		{"TC-M5-07 none in it", "?stage=Withdrawn", 200, "", "Withdrawn", ""},
		{"TC-M5-08 due list stays", "?stage=Offer", 200, "Gamma", "Offer", ""},
		{"TC-M5-09 unknown stage", "?stage=Foo", 422, "Acme Beta Gamma", "", "Unknown stage: Foo"},
		{"TC-M5-09 markup", "?stage=%3Cb%3E", 422, "Acme Beta Gamma", "", "Unknown stage: <b>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body := get(t, srv.URL+"/"+c.query)
			if status != c.status || errorText(body) != c.err {
				t.Errorf("status %d, %q; want %d, %q", status, errorText(body), c.status, c.err)
			}
			list := listSection(t, body)
			for _, a := range filterApps {
				if strings.Contains(list, "<td>"+a.Company+"</td>") != strings.Contains(c.listed, a.Company) {
					t.Errorf("%s listed or missing by mistake", a.Company)
				}
			}
			if none := strings.Contains(list, "<p>No applications in "+c.selected+"</p>"); none != (c.listed == "") {
				t.Errorf("empty message shown: %v", none)
			}
			if !strings.Contains(dueSection(t, body), "<td>Acme</td>") {
				t.Error("the due list is filtered")
			}
			_, sel, _ := strings.Cut(list, `<select id="stage-filter" name="stage">`)
			sel, _, _ = strings.Cut(sel, "</select>")
			m := regexp.MustCompile(`<option selected>(.*?)</option>`).FindStringSubmatch(sel)
			if got := strings.Join(m, " "); (c.selected == "") != (m == nil) || !strings.HasSuffix(got, c.selected) {
				t.Errorf("selected in the filter: %q, want %q", got, c.selected)
			}
			if !strings.Contains(sel, `<option value="">All stages</option>`) || strings.Count(sel, "<option") != 8 {
				t.Errorf("the filter offers\n%s", sel)
			}
		})
	}
}

// TC-M5-10, and M5-T06 for the other forms.
func TestFilterCarriesOver(t *testing.T) {
	id := filterApps[0].ID
	forms := map[string]url.Values{
		"/stage": {"stage": {"Screening"}}, "/done": {}, "": detailsForm(nil), "/follow-up": {"follow_up": {"2030-01-15"}}, "/delete": {},
	}
	for page, form := range forms {
		for filter, want := range map[string]string{"Offer": "/?stage=Offer", "": "/", "Foo": "/", "//evil.example": "/"} {
			srv, _ := newServer(t, day, filterApps)
			form.Set("filter", filter)
			if status, location, _ := post(t, appURL(srv.URL, id, page), form, nil); status != 303 || location != want {
				t.Errorf("POST %q with filter %q: status %d to %q, want 303 to %q", page, filter, status, location, want)
			}
		}
	}
}

func TestFilterInPages(t *testing.T) { // M5-T06
	srv, _ := newServer(t, day, filterApps)
	const hidden = `<input type="hidden" name="filter" value="Offer">`
	id := filterApps[2].ID
	_, list := get(t, srv.URL+"/?stage=Offer")
	// One due row and one listed row.
	if n := strings.Count(list, hidden); n != 2 {
		t.Errorf("the list carries the filter in %d forms, want 2", n)
	}
	for _, page := range []string{"/edit", "/delete"} {
		link := "/applications/" + id + page
		if !strings.Contains(list, `href="`+link+`?filter=Offer"`) {
			t.Errorf("the %s link loses the filter", page)
		}
		_, body := get(t, srv.URL+link+"?filter=Offer")
		if strings.Count(body, hidden) != strings.Count(body, "<form") || !strings.Contains(body, `<a href="/?stage=Offer">`) {
			t.Errorf("%s loses the filter:\n%s", page, body)
		}
		_, body = get(t, srv.URL+link+"?filter=Foo")
		if strings.Contains(body, "Foo") || !strings.Contains(body, `<a href="/">`) {
			t.Errorf("%s keeps an unknown filter", page)
		}
	}
	// Refused forms keep it too.
	_, _, body := post(t, appURL(srv.URL, id, ""), url.Values{"filter": {"Offer"}}, nil)
	if strings.Count(body, hidden) != 2 || !strings.Contains(body, `<a href="/?stage=Offer">`) {
		t.Error("refused details lose the filter")
	}
	_, _, body = post(t, appURL(srv.URL, id, "/follow-up"), url.Values{"filter": {"Offer"}, "follow_up": {"x"}}, nil)
	if strings.Count(body, hidden) != 2 {
		t.Error("a refused follow-up date loses the filter")
	}
	for _, page := range []string{"", "/follow-up", "/stage", "/done", "/delete"} {
		form := detailsForm(map[string]string{"filter": "Offer", "stage": "Saved"})
		_, _, body = post(t, appURL(srv.URL, strings.Repeat("a", 32), page), form, nil)
		if l := listSection(t, body); !strings.Contains(l, "<option selected>Offer</option>") || strings.Contains(l, "<td>Acme</td>") {
			t.Errorf("not found on %q loses the filter", page)
		}
	}
}

func TestFilterControls(t *testing.T) { // TC-M5-16
	srv, _ := newServer(t, day, filterApps)
	_, body := get(t, srv.URL)
	if p := unlabeled(body); p != nil {
		t.Errorf("%q", p)
	}
	for _, want := range []string{`<label for="stage-filter">Show stage</label>`, `<button type="submit">Mark done<span class="sr-only"> Acme</span></button>`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s", want)
		}
	}
}
