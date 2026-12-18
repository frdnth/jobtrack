package main

import (
	"bufio"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store/storetest"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
	"jobtrack/internal/web"
)

type route struct {
	Method, Path string     // Path holds {id}, as in the contract
	Form         url.Values // for POST; it would succeed if it got through
}

func (r route) String() string { return r.Method + " " + r.Path }

// routes is every route built so far.
var routes = []route{
	{"GET", "/", nil},
	{"POST", "/applications", url.Values{"id": {tracker.NewID()}, "company": {"Evil"}, "job_title": {"X"}, "stage": {"Applied"}}},
	{"POST", "/applications/{id}", url.Values{"company": {"Evil"}, "job_title": {"X"}}},
	{"GET", "/applications/{id}/edit", nil},
	{"POST", "/applications/{id}/stage", url.Values{"stage": {"Offer"}}},
	{"POST", "/applications/{id}/follow-up", url.Values{"follow_up": {"2030-01-01"}}},
	{"GET", "/applications/{id}/delete", nil},
	{"POST", "/applications/{id}/delete", nil},
	{"GET", "/static/style.css", nil},
}

// notBuilt is what the contract has and the app doesn't yet.
var notBuilt = []route{{"POST", "/applications/{id}/done", nil}} // M5

// guarded serves the real app behind the real guard, with 3 applications. do sends a route's
// request for the first of them.
func guarded(t *testing.T) (do func(r route, form url.Values, header map[string]string) (status int, body string), dataPath, origin string) {
	t.Helper()
	tr, path := trackertest.New(t, "2026-12-17", storetest.Generate(3, time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)))
	srv := httptest.NewServer(wrap(web.New(tr)))
	t.Cleanup(srv.Close)
	return func(r route, form url.Values, header map[string]string) (int, string) {
		t.Helper()
		url := srv.URL + strings.ReplaceAll(r.Path, "{id}", fmt.Sprintf("%032x", 1))
		res, body := send(t, r.Method, url, form.Encode(), header)
		return res.StatusCode, body
	}, path, srv.URL
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A route that is in the contract but not in this file would skip the tests below.
func TestRoutesMatchContract(t *testing.T) { // M4-T01
	var contract, known []string
	var path string
	pathLine, methodLine := regexp.MustCompile(`^  (/\S*):\s*$`), regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
	lines := bufio.NewScanner(strings.NewReader(readFile(t, "../../docs/architecture/api/openapi.yaml")))
	for lines.Scan() && lines.Text() != "components:" {
		if m := pathLine.FindStringSubmatch(lines.Text()); m != nil {
			path = m[1]
		}
		if m := methodLine.FindStringSubmatch(lines.Text()); m != nil {
			contract = append(contract, strings.ToUpper(m[1])+" "+path)
		}
	}
	for _, r := range slices.Concat(routes, notBuilt) {
		known = append(known, r.String())
	}
	slices.Sort(contract)
	slices.Sort(known)
	if !slices.Equal(contract, known) {
		t.Errorf("the contract has\n%s\nthis file has\n%s", strings.Join(contract, "\n"), strings.Join(known, "\n"))
	}
}

func TestRoutesRefuseForeignPosts(t *testing.T) { // TC-M4-01
	do, path, origin := guarded(t)
	before := readFile(t, path)
	for _, r := range routes {
		if r.Method != "POST" {
			continue
		}
		for name, header := range map[string]map[string]string{
			"foreign origin": {"Origin": "http://evil.example"}, "cross-site": {"Sec-Fetch-Site": "cross-site"},
		} {
			status, body := do(r, r.Form, header)
			if status != 403 || !strings.Contains(body, "Forbidden") || readFile(t, path) != before {
				t.Errorf("%s, %s: status %d, or the file changed", r, name, status)
			}
		}
	}
	// The same forms do work from the app's own pages. Delete comes last in routes.
	for _, r := range routes {
		if r.Method != "POST" {
			continue
		}
		before := readFile(t, path)
		if status, _ := do(r, r.Form, map[string]string{"Origin": origin}); status != 303 || readFile(t, path) == before {
			t.Errorf("%s, own origin: status %d, or the file did not change", r, status)
		}
	}
}

func TestRoutesRefuseForeignHosts(t *testing.T) { // TC-M4-02
	do, path, _ := guarded(t)
	before := readFile(t, path)
	for _, r := range routes {
		status, body := do(r, r.Form, map[string]string{"Host": "evil.example:4545"})
		if status != 403 || !strings.Contains(body, "Forbidden") || readFile(t, path) != before {
			t.Errorf("%s: status %d, or the file changed", r, status)
		}
	}
}

func TestRoutesTooLarge(t *testing.T) { // M4-T01
	do, path, _ := guarded(t)
	before := readFile(t, path)
	tooLarge := url.Values{"pad": {strings.Repeat("x", 131069)}}
	if n := len(tooLarge.Encode()); n != 131073 {
		t.Fatalf("the body is %d bytes, want one over the cap", n)
	}
	for _, r := range routes {
		if r.Method != "POST" {
			continue
		}
		status, body := do(r, tooLarge, nil)
		if status != 413 || !strings.Contains(body, "Request too large") || readFile(t, path) != before {
			t.Errorf("%s: status %d, or the file changed", r, status)
		}
	}
}
