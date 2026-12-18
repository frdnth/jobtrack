package web

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
)

func record(n string, a store.Application) store.Application {
	a.ID = strings.Repeat("0", 31) + n
	if a.Stage == "" {
		a.Stage = "Applied"
	}
	return a
}

func TestListEmpty(t *testing.T) { // TC-M1-03
	srv, _ := newServer(t, day, nil)
	status, body := get(t, srv.URL)
	if status != 200 || !strings.Contains(body, "No applications yet") || errorText(body) != "" {
		t.Errorf("status %d:\n%s", status, body)
	}
}

func TestList(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	srv, _ := newServer(t, day, []store.Application{
		record("1", store.Application{Company: "Oldest", JobTitle: "Tester", UpdatedAt: at,
			Notes: "<script>alert(1)</script>"}),
		record("2", store.Application{Company: "Newest", JobTitle: "Engineer", Stage: "Offer", UpdatedAt: at.Add(2 * time.Hour),
			JobURL: "https://example.com/job?id=1&x=2", DateApplied: "2026-12-10", FollowUp: "2026-12-24"}),
		record("3", store.Application{Company: "Middle", JobTitle: "Analyst", Stage: "Saved", UpdatedAt: at.Add(time.Hour)}),
	})
	_, body := get(t, srv.URL)

	t.Run("TC-M1-12 newest changed first with every column", func(t *testing.T) {
		rows := regexp.MustCompile(`(?s)<tr>\n<td>.*?</tr>`).FindAllString(body, -1)
		want := [][]string{
			{"Newest", "Engineer", "<td>Offer</td>", "<td>2026-12-10</td>", "<td>2026-12-24</td>"},
			{"Middle", "Analyst", "<td>Saved</td>", "<td>-</td>\n<td>-</td>"},
			{"Oldest", "Tester", "<td>Applied</td>", "<td>-</td>\n<td>-</td>"},
		}
		if len(rows) != len(want) {
			t.Fatalf("%d rows, want %d", len(rows), len(want))
		}
		for i, row := range rows {
			for _, w := range want[i] {
				if !strings.Contains(row, w) {
					t.Errorf("row %d has no %q:\n%s", i+1, w, row)
				}
			}
		}
	})
	t.Run("TC-M1-13 company link", func(t *testing.T) {
		link := `<a href="https://example.com/job?id=1&amp;x=2" target="_blank" rel="noopener noreferrer">Newest</a>`
		if !strings.Contains(body, link) {
			t.Errorf("no %s", link)
		}
		if !strings.Contains(body, "<td>Middle</td>") {
			t.Error("a company without a URL is not plain text")
		}
	})
	t.Run("TC-M1-14 markup in notes is text", func(t *testing.T) {
		if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") || strings.Contains(body, "<script") {
			t.Error("notes are not escaped")
		}
	})
	t.Run("TC-M1-20 nothing external", func(t *testing.T) { // the headers are checked in cmd/jobtrack
		if m := regexp.MustCompile(`<link[^>]+href="https?://|\ssrc="https?://`).FindString(body); m != "" {
			t.Errorf("external asset: %s", m)
		}
		status, css := get(t, srv.URL+"/static/style.css")
		if status != 200 || strings.Contains(css, "url(") || strings.Contains(css, "@import") {
			t.Errorf("stylesheet: status %d, or it loads something", status)
		}
	})
	t.Run("TC-M1-23 every visible control has a label", func(t *testing.T) {
		n := 0
		for _, tag := range regexp.MustCompile(`<(input|select|textarea)\b[^>]*>`).FindAllString(body, -1) {
			if strings.Contains(tag, `type="hidden"`) {
				continue
			}
			n++
			id := regexp.MustCompile(`\sid="([^"]+)"`).FindStringSubmatch(tag)
			if id == nil || !regexp.MustCompile(`<label for="`+id[1]+`">[^<]+</label>`).MatchString(body) {
				t.Errorf("no label for %s", tag)
			}
		}
		if n != 9 { // 6 in the add form and a stage select in each of the 3 rows
			t.Errorf("%d visible controls, want 9", n)
		}
	})
}
