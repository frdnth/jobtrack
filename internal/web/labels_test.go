package web

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store/storetest"
)

func TestLabels(t *testing.T) { // TC-M4-03
	srv, _ := newServer(t, day, storetest.Generate(3, time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)))
	app := appURL(srv.URL, fmt.Sprintf("%032x", 1), "")
	_, list := get(t, srv.URL)
	_, edit := get(t, app+"/edit")
	_, _, refused := post(t, app, url.Values{"company": {""}}, nil)
	_, del := get(t, app+"/delete")
	for _, c := range []struct {
		name, body string
		controls   int // visible ones
	}{
		{"list", list, 10},
		{"edit", edit, 6},
		{"edit, refused", refused, 6},
		{"delete", del, 0},
	} {
		if p := unlabeled(c.body); p != nil {
			t.Errorf("%s page: %q", c.name, p)
		}
		hidden := strings.Count(c.body, `type="hidden"`)
		if n := len(controlTag.FindAllString(c.body, -1)) - hidden; n != c.controls {
			t.Errorf("%s page: %d visible controls, want %d", c.name, n, c.controls)
		}
		if !strings.Contains(c.body, "<button") {
			t.Errorf("%s page: no button", c.name)
		}
	}
}

func TestUnlabeled(t *testing.T) { // M4-T02
	for body, want := range map[string]int{
		`<label for="a">A</label><input id="a">`:                         0,
		`<input type="hidden" name="a">`:                                 0,
		`<label for="a">A</label><input name="a">`:                       1,
		`<label for="b">A</label><select id="a">`:                        1,
		`<label for="a"> </label><textarea id="a">`:                      1,
		`<label for="a" class="sr-only">A</label><input id="a">`:         1,
		`<label for="a">A</label><input id="a"><input id="a">`:           2,
		`<label for="a">A</label><input id="a"><input id="b" name="bb">`: 1,
	} {
		if got := unlabeled(body); len(got) != want {
			t.Errorf("%s: %q, want %d problems", body, got, want)
		}
	}
}
