# ADR-004: Standard library tests plus a manual browser checklist
Status: Accepted
Date: 2026-12-10

## Context
Constitution principle 2: every requirement is testable, and every test traces to one. The NFRs need timed tests with 500 records (NFR-001, NFR-002), restart tests (FR-012, NFR-008), an Origin test (NFR-005), and checks in three browsers by keyboard (NFR-006, NFR-007). There are no JavaScript pages to drive (ADR-002). The budget is $0 and one week. The PRD doesn't name a test tool, so I chose one.

## Options
- Go `testing` with `net/http/httptest` for handlers, `os/exec` for start and restart tests against the built binary, and a written manual checklist for browser, keyboard and network checks: no dependency, and it runs with `go test ./...`. / Browser checks are manual, about 20 minutes per browser before a release, and can be skipped by mistake.
- Add Playwright (through Node or a Go binding) to automate the browser checks: repeatable runs in all three engines. / A Node toolchain or a third-party Go module plus downloaded browser builds. It is a new dependency the constitution's ladder would block for a one-week build. WebKit under Playwright is not the same as Safari (UNVERIFIED how close it is).
- A third-party assertion library (such as testify): shorter assertions. / A dependency where `if got != want` does the job.

## Decision
The first option. The pages have no JavaScript, so httptest responses can check every status code, message and escaped value. The browser itself only adds rendering, keyboard focus and request headers, which the manual checklist covers. The deciding reason is constitution ladder step 2.

## Consequences
- `go test ./...` runs all automated tests, including the 500-record timed tests. They log timings with `t.Logf`, so `go test -v -run Perf ./...` prints the numbers the release criteria ask to write down.
- CMP-tracker takes a clock function so date rules can be tested on fixed dates. Process tests seed data relative to the real today.
- The manual checklist (NFR-003, NFR-004, NFR-006, NFR-007) lives in the test strategy and must be run in Chrome, Safari and Firefox before release.
