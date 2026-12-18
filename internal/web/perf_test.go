package web

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"jobtrack/internal/store/storetest"
	"jobtrack/internal/tracker"
)

const (
	perfRuns    = 20
	perfRecords = 500
)

// perfServer serves 500 records, as of today.
func perfServer(t *testing.T) string {
	now := time.Now()
	srv, _ := newServer(t, now.Format(tracker.DateLayout), storetest.Generate(perfRecords, now))
	return srv.URL
}

// perfRun times request perfRuns times, following redirects, so a post includes the page the user
// sees next. The cold first run counts too. It logs the times and fails if the slowest reaches limit.
func perfRun(t *testing.T, name string, limit time.Duration, request func(i int) (*http.Response, error)) {
	t.Helper()
	var times []time.Duration
	for i := range perfRuns {
		start := time.Now()
		res, err := request(i)
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		times = append(times, time.Since(start))
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("run %d: status %d, %v", i+1, res.StatusCode, err)
		}
	}
	slices.Sort(times)
	slowest := times[perfRuns-1]
	t.Logf("%s median=%v slowest=%v", name, (times[perfRuns/2-1]+times[perfRuns/2])/2, slowest)
	if slowest >= limit {
		t.Errorf("%s: slowest %v, want under %v", name, slowest, limit)
	}
}

func TestPerfList(t *testing.T) { // TC-M2-13
	base := perfServer(t)
	perfRun(t, "GET /", time.Second, func(int) (*http.Response, error) { return http.Get(base) })
}

func TestPerfCreate(t *testing.T) { // TC-M2-14
	base := perfServer(t)
	perfRun(t, "createApplication", 500*time.Millisecond, func(int) (*http.Response, error) {
		return http.PostForm(base+"/applications", addForm(nil))
	})
}

func TestPerfChangeStage(t *testing.T) { // TC-M2-14
	base := perfServer(t)
	perfRun(t, "changeApplicationStage", 500*time.Millisecond, func(i int) (*http.Response, error) {
		return http.PostForm(fmt.Sprintf("%s/applications/%032x/stage", base, i+1), url.Values{"stage": {"Interviewing"}})
	})
}

func TestPerfUpdate(t *testing.T) { // TC-M3-15
	base := perfServer(t)
	perfRun(t, "updateApplication", 500*time.Millisecond, func(i int) (*http.Response, error) {
		id := fmt.Sprintf("%032x", i+1)
		return http.PostForm(appURL(base, id, ""), detailsForm(map[string]string{"company": "Edited " + id}))
	})
}

func TestPerfDelete(t *testing.T) { // TC-M3-15
	base := perfServer(t)
	perfRun(t, "deleteApplication", 500*time.Millisecond, func(i int) (*http.Response, error) {
		return http.PostForm(appURL(base, fmt.Sprintf("%032x", i+1), "/delete"), nil)
	})
}

func TestPerfMarkDone(t *testing.T) { // TC-M5-15
	base := perfServer(t)
	perfRun(t, "markFollowUpDone", 500*time.Millisecond, func(i int) (*http.Response, error) {
		return http.PostForm(appURL(base, fmt.Sprintf("%032x", 2*i+1), "/done"), nil) // the odd ones are overdue
	})
}
