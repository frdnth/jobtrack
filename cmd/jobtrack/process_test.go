package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/store/storetest"
	"jobtrack/internal/tracker"
)

var binary string // built once by TestMain

func TestMain(m *testing.M) {
	os.Exit(func() int {
		dir, err := os.MkdirTemp("", "jobtrack")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer os.RemoveAll(dir)
		binary = filepath.Join(dir, "jobtrack")
		if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "go build: %v\n%s", err, out)
			return 1
		}
		return m.Run()
	}())
}

type proc struct {
	t   *testing.T
	cmd *exec.Cmd
	url string // without the last slash
}

// start runs the binary on a free port and waits until it prints its address.
func start(t *testing.T, dataPath string, extra ...string) *proc {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"-addr", "127.0.0.1:0", "-data", dataPath}, extra...)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	line, _ := bufio.NewReader(out).ReadString('\n')
	_, url, ok := strings.Cut(strings.TrimSpace(line), "jobtrack is running at ")
	if !ok {
		cmd.Wait()
		t.Fatalf("no address printed: %q\n%s", line, stderr.String())
	}
	return &proc{t, cmd, strings.TrimSuffix(url, "/")}
}

// stop presses Ctrl-C and waits for a clean exit.
func (p *proc) stop() {
	p.t.Helper()
	p.cmd.Process.Signal(os.Interrupt)
	if err := p.cmd.Wait(); err != nil {
		p.t.Errorf("stop: %v", err)
	}
}

func (p *proc) kill() {
	p.cmd.Process.Kill()
	p.cmd.Wait()
}

func (p *proc) list() string {
	p.t.Helper()
	res, body := send(p.t, "GET", p.url+"/", "", nil)
	if res.StatusCode != 200 {
		p.t.Fatalf("GET /: status %d", res.StatusCode)
	}
	return body[strings.Index(body, "All applications"):] // without the add form, whose id changes
}

func (p *proc) add(company string) {
	p.t.Helper()
	if res, _ := send(p.t, "POST", p.url+"/applications", addForm(company), nil); res.StatusCode != 303 {
		p.t.Fatalf("add %s: status %d", company, res.StatusCode)
	}
}

// refused runs the binary expecting it to exit by itself with an error, and returns what it printed.
func refused(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command(binary, args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	timer := time.AfterFunc(10*time.Second, func() { cmd.Process.Kill() })
	defer timer.Stop()
	cmd.Wait()
	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Errorf("exit status %d, want 1\n%s", code, out.String())
	}
	return out.String()
}

func dataPath(t *testing.T) string {
	return filepath.Join(t.TempDir(), "jobtrack", "applications.json")
}

func TestStart(t *testing.T) { // TC-M1-01
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	p := start(t, dataPath(t), "-addr", addr) // the last -addr wins
	if p.url != "http://"+addr {
		t.Errorf("printed %s, want http://%s", p.url, addr)
	}
	if !strings.Contains(p.list(), "No applications yet") {
		t.Error("the first page is not empty")
	}
	p.stop()
}

func TestAddressInUse(t *testing.T) { // TC-M1-02
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	addr := ln.Addr().String()
	if out := refused(t, "-addr", addr, "-data", dataPath(t)); out != "Address "+addr+" is already in use\n" {
		t.Errorf("printed %q", out)
	}
}

func TestNotLoopback(t *testing.T) { // TC-M1-21
	out := refused(t, "-addr", "0.0.0.0:0", "-data", dataPath(t))
	if out != "Address 0.0.0.0:0 is not a loopback address; use 127.0.0.1\n" {
		t.Errorf("printed %q", out)
	}
}

func TestRestart(t *testing.T) { // TC-M1-15
	path := dataPath(t)
	p := start(t, path)
	p.add("Acme")
	p.add("Globex")
	before := p.list()
	p.stop()
	if !strings.Contains(before, "Acme") || !strings.Contains(before, "Globex") {
		t.Fatalf("not listed before the restart:\n%s", before)
	}
	if after := start(t, path).list(); after != before {
		t.Errorf("the list changed over a restart:\n%s\nwas:\n%s", after, before)
	}
}

func TestKillRightAfterAdd(t *testing.T) { // TC-M1-16
	path := dataPath(t)
	p := start(t, path)
	p.add("Acme")
	p.kill()
	if !strings.Contains(start(t, path).list(), "Acme") {
		t.Error("the application is gone")
	}
}

func TestUnreadableData(t *testing.T) { // TC-M1-17
	rec := func(id, stage string) string { return fmt.Sprintf(`{"id": %q, "stage": %q}`, id, stage) }
	list := func(recs ...string) string {
		return `{"version": 1, "applications": [` + strings.Join(recs, ", ") + `]}`
	}
	id := strings.Repeat("a", 32)
	for _, c := range []struct{ name, data, reason string }{
		{"invalid JSON", `{"version": 1, "appl`, "invalid JSON: "},
		{"unknown key", `{"version": 1, "applications": [], "x": 1}`, "invalid JSON: "},
		{"trailing data", list() + list(), "invalid JSON: "},
		{"version 2", `{"version": 2, "applications": []}`, "unsupported version 2"},
		{"unknown stage", list(rec(id, "Hired")), `record 1: unknown stage "Hired"`},
		{"malformed id", list(rec("A1", "Applied")), `record 1: malformed id "A1"`},
		{"duplicate id", list(rec(id, "Applied"), rec(id, "Saved")), "duplicate id " + id},
	} {
		t.Run("TC-M1-17 "+c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "applications.json")
			if err := os.WriteFile(path, []byte(c.data), 0o600); err != nil {
				t.Fatal(err)
			}
			if out := refused(t, "-addr", "127.0.0.1:0", "-data", path); !strings.HasPrefix(out, "Cannot read stored data: "+c.reason) {
				t.Errorf("printed %q", out)
			}
			after, err := os.ReadFile(path)
			if err != nil || sha256.Sum256(after) != sha256.Sum256([]byte(c.data)) {
				t.Errorf("the file changed (%v)", err)
			}
		})
	}
}

func TestOldRecordsStay(t *testing.T) { // TC-M1-24
	path := dataPath(t)
	old := time.Now().AddDate(-2, 0, 0)
	seed := storetest.Generate(5, old)
	for i := range seed {
		seed[i].DateApplied = old.Format(tracker.DateLayout)
		seed[i].JobURL = "https://example.com/" + seed[i].ID
	}
	storetest.Write(t, path, seed)
	start(t, path).stop()
	p := start(t, path)
	body := p.list()
	for _, a := range seed {
		for _, want := range []string{">" + a.Company + "<", ">" + a.JobTitle + "<", a.JobURL, a.Notes, a.DateApplied, a.FollowUp} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: the list has no %q", a.Company, want)
			}
		}
	}
	p.stop()
	s, err := store.Open(path, tracker.CheckStored)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(s.All()); got != fmt.Sprint(seed) {
		t.Error("stored records changed")
	}
}
