package web

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker/trackertest"
)

const day = "2026-12-17"

func newServer(t testing.TB, date string, seed []store.Application) (srv *httptest.Server, dataPath string) {
	t.Helper()
	tr, path := trackertest.New(t, date, seed)
	srv = httptest.NewServer(New(tr))
	t.Cleanup(srv.Close)
	return srv, path
}

func get(t testing.TB, url string) (status int, body string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(b)
}

// post never follows redirects.
func post(t testing.TB, url string, form url.Values, header map[string]string) (status int, location, body string) {
	t.Helper()
	req, err := http.NewRequest("POST", url, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header.Get("Location"), string(b)
}

var errorP = regexp.MustCompile(`(?s)<p id="error" role="alert">(.*?)</p>`)

// errorText is the text of p#error, or "" if the page has none.
func errorText(body string) string {
	if m := errorP.FindStringSubmatch(body); m != nil {
		return html.UnescapeString(m[1])
	}
	return ""
}

func readFile(t testing.TB, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// readOnly makes path's folder refuse new files, so a save fails.
func readOnly(t *testing.T, path string) {
	t.Helper()
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
}

var (
	controlTag = regexp.MustCompile(`<(?:input|select|textarea)\b[^>]*>`)
	idAttr     = regexp.MustCompile(`\sid="([^"]*)"`)
)

// unlabeled lists what is wrong with the labels of a page's visible controls (NFR-006). Buttons are
// left out: their text is their label.
func unlabeled(body string) []string {
	var problems []string
	for _, tag := range controlTag.FindAllString(body, -1) {
		if strings.Contains(tag, `type="hidden"`) {
			continue
		}
		id := idAttr.FindStringSubmatch(tag)
		if id == nil {
			problems = append(problems, "no id: "+tag)
			continue
		}
		if n := strings.Count(body, ` id="`+id[1]+`"`); n != 1 {
			problems = append(problems, fmt.Sprintf("id used %d times: %s", n, tag))
		}
		label := regexp.MustCompile(`(?s)<label for="` + regexp.QuoteMeta(id[1]) + `"([^>]*)>(.*?)</label>`).FindStringSubmatch(body)
		if label == nil || strings.Contains(label[1], "sr-only") || strings.TrimSpace(label[2]) == "" {
			problems = append(problems, "no visible label: "+tag)
		}
	}
	return problems
}
