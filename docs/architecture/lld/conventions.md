# LLD conventions: jobtrack

## Conventions

### Layout and imports
- Module `jobtrack`. `go.mod` sits at the repo root. Its `go` line is the installed toolchain's version, which must include net/http CrossOriginProtection (added in Go 1.25, UNVERIFIED: check `go version` and `src/net/http/csrf.go`).
- `cmd/jobtrack` is package main (CMP-server). `internal/web` is CMP-web, `internal/tracker` is CMP-tracker, `internal/store` is CMP-store.
- Import direction in non-test code: main → web → tracker → store. `web` never imports `store`: `tracker` exports `type Application = store.Application` and web uses that name. `main` imports `store` only to call `store.Open` and pass it `tracker.CheckStored`.
- Test-only packages, imported from `_test.go` files only: `internal/store/storetest` and `internal/tracker/trackertest`.
- Libraries: standard library only (HLD stack). No third-party module, so `go.sum` stays absent.
- One package per folder, files named for what they hold (`validate.go`, `dates.go`), never `utils.go`, `common.go` or `helpers.go`.

### Data and time
- Dates are `string` in `YYYY-MM-DD` form, `""` meaning none. `tracker.DateLayout = "2006-01-02"`. Two dates compare with `<`, `==`, `>` on the strings (fixed width, so string order is date order).
- The clock is `func() time.Time`, given to `tracker.New`. It returns local time. "Today" is always `now().Format(DateLayout)`: never convert to UTC first (A-006).
- Date arithmetic parses the string as UTC midnight, so DST never shifts a day. Only `tracker/dates.go` does date arithmetic.
- `UpdatedAt` is `now().UTC()`.
- Ids are 32 lowercase hex characters. `tracker.NewID()` makes them. `tracker.ValidID` checks them.
- Lengths count characters: `utf8.RuneCountInString`, never `len`.

### Errors
- One way to fail across layers:
  - `store` returns `store.ErrNoChange` (a callback's "write nothing" signal, never reaches callers) and `*store.SaveError` (wraps the OS error).
  - `tracker` returns `tracker.ErrNotFound`, `tracker.ErrSave` and `*tracker.ValidationError{Msg string}` (Error() is Msg, the exact PRD text). It maps `*store.SaveError` to `ErrSave` with `fmt.Errorf("%w: %v", ErrSave, err)`. Callers test with `errors.Is` and `errors.As`.
  - `web` turns tracker errors into responses in one place, `(*server).fail` (see LLD M1). No handler writes its own error status.
- Wrap with `%w` and add context only where the caller can't know it. Never panic, except `NewID` when crypto/rand fails.
- The messages and statuses in the PRD and `api/openapi.yaml` are copied word for word into constants next to the code that produces them. Tests compare against literals, not the constants.

### Logging
- `log/slog` only, through `slog.Default()`. `main` sets a text handler on stderr at start. Levels: Info for start and stop, Error for a failed save and any unexpected error.
- Never log field values (company, title, notes, URL) or request bodies. Log the OS error and the data file path.

### Pages
- html/template only, parsed once at start from the embedded `templates/*.html`. Fields are always `{{.X}}`, never `template.HTML`.
- The CSP is `default-src 'none'`, `style-src 'self'` and `img-src data:` (only for the empty `<link rel="icon" href="data:,">` in every page head, which stops the `/favicon.ico` request): no `style=` attributes, no `<script>`, no inline `<style>`, no external URLs. Visual tweaks go in `static/style.css`.
- Form inputs are `type="text"` or `select` and `textarea`, never `required`, `maxlength`, `type="url"` or `type="date"`, because browser checks would stop the request before the server's PRD message appears.
- Every visible input, select and textarea has a `<label for>` with its id. Hidden inputs are exempt.
- Every page starts with `{{template "top" .}}` and ends with `{{template "bottom" .}}` from `base.html`. The error message is the single `<p id="error" role="alert">`.
- Pages are sent with `Cache-Control: no-store`.

### Tests
- Standard library `testing`, `net/http/httptest`, `os/exec`. No assertion library, no HTML parser: pages are checked with `strings.Contains` and `regexp` over the generated markup.
- Table-driven where cases differ only in data. Every test function or `t.Run` name starts with its test case id from the plan, for example `t.Run("TC-M1-05 company only spaces", ...)`. A check the plan lists only as a task detail has no TC id and starts with the task id (`M4-T01 413 POST /applications`).
- Tests of `tracker` that need `trackertest` live in `package tracker_test`. Tests of unexported helpers (`dates.go`) live in `package tracker` and don't import `trackertest` (it would be an import cycle).
- Each test uses `t.TempDir()` for its data file and a free port (`127.0.0.1:0`). Nothing is shared between tests.
- Performance tests are named `TestPerf...` so `go test -v -run Perf ./...` selects them.

### Shared helpers
```go
// internal/store/storetest (test-only)
func Write(t testing.TB, path string, apps []store.Application)       // ADR-001 file, mode 0600; creates the folder
func Generate(n int, today time.Time) []store.Application             // n valid records, see LLD M1 Notes

// internal/tracker/trackertest (test-only)
func At(date string) func() time.Time                                  // clock fixed at 12:00 local on date "YYYY-MM-DD"
func New(t testing.TB, date string, seed []store.Application) (*tracker.Tracker, string) // temp store seeded and opened, returns the data file path

// internal/web
func WriteError(w http.ResponseWriter, status int, msg string)        // minimal error page, also used by the guard in CMP-server

// internal/web tests (helpers_test.go)
func newServer(t testing.TB, date string, seed []store.Application) (srv *httptest.Server, dataPath string)
func get(t testing.TB, url string) (status int, body string)
func post(t testing.TB, url string, form url.Values, header map[string]string) (status int, location string, body string) // never follows redirects
func errorText(body string) string                                    // text of p#error, html-unescaped, "" if absent
func unlabeled(body string) []string                                  // added in M4: problems found in a page's visible controls, nil when none (see LLD M4)
```
- `tracker.NewID() string`, `tracker.ValidID(id string) bool`, `tracker.IsStage(s string) bool`, `tracker.Stages []string` are used by web and tests.
