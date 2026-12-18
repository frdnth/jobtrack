package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store/storetest"
	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
	"jobtrack/internal/web"
)

// send makes one request without following redirects. A "Host" in header replaces the URL's.
func send(t *testing.T, method, url, body string, header map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	req.Host = header["Host"]
	res, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(b)
}

func addForm(company string) string {
	return url.Values{"id": {tracker.NewID()}, "company": {company}, "job_title": {"Engineer"}}.Encode()
}

func TestGuard(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ })))
	defer srv.Close()
	own := strings.TrimPrefix(srv.URL, "http://")
	port := own[strings.LastIndex(own, ":"):]
	for _, c := range []struct {
		name, method string
		header       map[string]string
		allowed      bool
	}{
		{"TC-M1-21 own address", "GET", map[string]string{"Host": own}, true},
		{"TC-M1-21 localhost", "GET", map[string]string{"Host": "LocalHost" + port}, true},
		{"TC-M1-21 another name", "GET", map[string]string{"Host": "evil.example" + port}, false},
		{"TC-M1-21 another port", "GET", map[string]string{"Host": "127.0.0.1:1"}, false},
		{"TC-M1-21 no port", "GET", map[string]string{"Host": "127.0.0.1"}, false},
		{"TC-M1-21 rebound name with its own origin", "POST", map[string]string{"Host": "evil.example" + port, "Origin": "http://evil.example" + port}, false},
		{"TC-M1-22 foreign origin", "POST", map[string]string{"Origin": "http://evil.example"}, false},
		{"TC-M1-22 another local port", "POST", map[string]string{"Origin": "http://127.0.0.1:1"}, false},
		{"TC-M1-22 cross-site", "POST", map[string]string{"Sec-Fetch-Site": "cross-site"}, false},
		{"TC-M1-22 same-site", "POST", map[string]string{"Sec-Fetch-Site": "same-site"}, false},
		{"TC-M1-22 same-origin", "POST", map[string]string{"Sec-Fetch-Site": "same-origin"}, true},
		{"TC-M1-22 typed by the user", "POST", map[string]string{"Sec-Fetch-Site": "none"}, true},
		{"TC-M1-22 own origin", "POST", map[string]string{"Origin": srv.URL}, true},
		{"TC-M1-22 not a browser", "POST", nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			calls = 0
			res, body := send(t, c.method, srv.URL, "", c.header)
			if c.allowed && (res.StatusCode != 200 || calls != 1) {
				t.Errorf("status %d, %d calls; want it let through", res.StatusCode, calls)
			}
			if !c.allowed && (res.StatusCode != 403 || calls != 0 || !strings.Contains(body, `<p id="error" role="alert">Forbidden</p>`)) {
				t.Errorf("status %d, %d calls; want 403 Forbidden:\n%s", res.StatusCode, calls, body)
			}
			// TC-M1-20
			if got := res.Header.Get("Content-Security-Policy"); got != "default-src 'none'; style-src 'self'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'" {
				t.Errorf("Content-Security-Policy: %s", got)
			}
			if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options: %s", got)
			}
		})
	}
}

func TestForeignPostChangesNothing(t *testing.T) { // TC-M1-22
	tr, path := trackertest.New(t, "2026-12-17", storetest.Generate(1, time.Now()))
	srv := httptest.NewServer(wrap(web.New(tr)))
	defer srv.Close()
	before, _ := os.ReadFile(path)
	for _, c := range []struct {
		header map[string]string
		want   int
	}{
		{map[string]string{"Origin": "http://evil.example"}, 403},
		{map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{map[string]string{"Origin": srv.URL}, 303},
	} {
		res, _ := send(t, "POST", srv.URL+"/applications", addForm("Acme"), c.header)
		after, _ := os.ReadFile(path)
		if changed := string(after) != string(before); res.StatusCode != c.want || changed != (c.want == 303) {
			t.Errorf("%v: status %d, file changed: %v", c.header, res.StatusCode, changed)
		}
	}
}
