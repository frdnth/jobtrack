package main

import (
	"maps"
	"os/exec"
	"regexp"
	"slices"
	"testing"
	"time"
)

// The README's timings table has a row for every operation the performance tests time, each under
// its limit. The values themselves differ from run to run, so they are not compared.
func TestReadmeTimings(t *testing.T) { // TC-M4-04
	cmd := exec.Command("go", "test", "-v", "-count=1", "-run", "Perf", "./internal/web")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	logged := timings(t, `(?m)perf_test\.go:\d+: (.+) median=(\S+) slowest=(\S+)$`, string(out))
	readme := timings(t, `(?m)^\| (GET /|\w+) \| ([\d.]+[µm]?s) \| ([\d.]+[µm]?s) \|`, readFile(t, "../../README.md"))

	want, got := slices.Sorted(maps.Keys(logged)), slices.Sorted(maps.Keys(readme))
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("the README times %q, the tests time %q", got, want)
	}
	for name, v := range readme {
		limit := 500 * time.Millisecond // NFR-002
		if name == "GET /" {
			limit = time.Second // NFR-001
		}
		if median, slowest := v[0], v[1]; median > slowest || slowest >= limit {
			t.Errorf("%s: median %v, slowest %v, limit %v", name, median, slowest, limit)
		}
	}
}

// timings reads name, median and slowest from each match of pattern in s.
func timings(t *testing.T, pattern, s string) map[string][2]time.Duration {
	t.Helper()
	found := map[string][2]time.Duration{}
	for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(s, -1) {
		median, err1 := time.ParseDuration(m[2])
		slowest, err2 := time.ParseDuration(m[3])
		if err1 != nil || err2 != nil {
			t.Fatalf("not a time: %s", m[0])
		}
		found[m[1]] = [2]time.Duration{median, slowest}
	}
	return found
}
