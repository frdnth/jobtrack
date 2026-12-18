# Test strategy: jobtrack

## Levels
| Level | What it covers | Tooling | Runs where |
|---|---|---|---|
| Unit | CMP-tracker rules on fixed dates: every validation message (AC-001.2 to AC-001.6, AC-003.3, AC-005.3), follow-up and date-applied rules (FR-004, FR-007, FR-011), due list and overdue labels (FR-006), list order and filter (FR-009, FR-010). CMP-store: load of missing, valid, malformed and unknown-version files, and files with an unknown stage, a malformed id or a duplicate id, all refused except missing and valid (AC-012.3, HLD Key flows, Start), a save that fails leaves memory and file unchanged (AC-012.4) | Go `testing`, an injected clock, temp folders from `t.TempDir()` | Laptop, `go test ./...` |
| Integration | CMP-web and CMP-server through HTTP: each operation in `api/openapi.yaml` with its status codes, `p#error` messages and 303 targets. Also: markup is escaped (AC-009.4), the Host and cross-origin guard (NFR-004, NFR-005), CSP and nosniff headers (NFR-003), resubmitted create, 404 after delete. Body cap: an add form (createApplication) and a details form (updateApplication) with every text field at its AC-001.4 limit in 4-byte characters each get 303 (the job URL is `https://` followed by 1,992 of them; about 88,700 encoded bytes in all), and the stored values, read back from the store and from the list page, match what was sent (AC-001.7, AC-002.4). A body of 131,073 bytes gets 413 on every POST operation, with the data file unchanged | `net/http/httptest` against the real handler wired to a real store in a temp folder | Laptop, `go test ./...` |
| Process | The built binary: print the address and serve it (AC-013.1), address in use (AC-013.2), non-loopback `-addr` refused, unreadable data file gives the message, a non-zero exit and an unchanged file (AC-012.3), stop and restart keeps every change (AC-012.1, AC-012.2, NFR-008) | `os/exec` running `go build` output with `-addr 127.0.0.1:0`-style free ports and `-data` in a temp folder | Laptop, `go test ./...` |
| Performance | 500 seeded records: full page time and each change's time (NFR-001, NFR-002) | Go `testing` with `time.Since` over a real TCP httptest server, results printed with `t.Logf` | Builder's laptop, `go test -v -run Perf ./...` |
| Manual acceptance | Journeys 1 to 3 in each browser, keyboard-only run, no external requests, second-device refusal (NFR-003, NFR-004, NFR-006, NFR-007) | The checklist below, browser developer tools | Builder's laptop, Chrome, Safari, Firefox |

Manual checklist, run once per browser before release:
1. Start the app with Wi-Fi off. Open the printed address, and in developer tools, Network tab, reload. Every request goes to 127.0.0.1 and none fails (NFR-003).
2. Using only Tab, Shift-Tab, Enter, Space and the arrow keys: add an application, change its stage, mark a due follow-up done, delete one through the confirm page. Every field has a visible label (NFR-006).
3. Walk Journeys 1 to 3 including their failure paths, and check each message against the PRD (NFR-007).
4. Open a local test page served from another port (for example `python3 -m http.server` serving a page with a form posting to `http://127.0.0.1:4545/applications/{id}/delete`). Submit it and check that the response is 403 and the application is still listed (NFR-005, ADR-003).
5. Once, not per browser: from a phone on the same Wi-Fi, open `http://{laptop LAN IP}:4545/`. The connection is refused (NFR-004).

## NFR verification
| NFR | How it is tested | Level | Pass condition |
|---|---|---|---|
| NFR-001 | Seed a data file with 500 records (half with due follow-ups, notes at 1000 characters), start the server, GET `/` 20 times | Performance | Slowest of 20 under 1 s; median and slowest logged |
| NFR-002 | With the same 500 records, time 20 runs each of createApplication, updateApplication, changeApplicationStage, markFollowUpDone and deleteApplication, including the response to the 303 | Performance | Slowest run of each operation under 500 ms; timings logged |
| NFR-003 | (a) An integration test asserts the CSP header and that the rendered HTML has no `http://` or `https://` in any `src` or stylesheet `href`. (b) Manual checklist step 1 | Integration, Manual | (a) passes; (b) zero non-127.0.0.1 requests in each browser |
| NFR-004 | (a) A process test starts with `-addr 0.0.0.0:{port}` and expects refusal. (b) An integration test sends `Host: evil.example:4545` and expects 403. (c) Manual checklist step 5 | Process, Integration, Manual | (a) non-zero exit; (b) 403 and no data change; (c) connection refused |
| NFR-005 | Integration tests POST to every change route with `Origin: http://evil.example`, then with `Sec-Fetch-Site: cross-site`, then with a matching Origin. Data file bytes are compared before and after. Manual checklist step 4 | Integration, Manual | Foreign requests get 403 and an unchanged file; the matching one succeeds |
| NFR-006 | Manual checklist step 2. An integration test checks that every visible control on the list, edit and delete-confirm pages (`input` other than `type=hidden`, `select`, `textarea`; buttons excluded, their text is their label) has a non-empty `label` with a matching `for` | Manual, Integration | Every step done by keyboard in all three browsers; test passes |
| NFR-007 | Manual checklist steps 1 to 4 in the latest stable Chrome, Safari and Firefox on macOS | Manual | All steps pass in all three; browser versions written down |
| NFR-008 | A process test seeds records with `updated_at`, `date_applied` and `follow_up` 2 years back, starts the binary, stops it, starts it again and lists | Process | Every seeded record is listed with unchanged fields |

## Test data
- Clock: CMP-tracker gets a `now` function. Unit tests pin it to fixed dates, including a month end, a leap day (2028-02-29) and a date just after a DST change, so "today + 7" and "Overdue by {days} days" are checked across them.
- Integration and process tests use the real clock and seed dates relative to today, such as today minus 3 or today plus 7.
- Seeds: a test helper writes a data file in the ADR-001 format with N generated records. The same helper produces the 500-record performance seed.
- Isolation: every test gets its own `t.TempDir()` data file and a free port, so nothing is shared and there is nothing to reset.
- Failed-save case: after load, the test makes the data folder read-only (`chmod 0500`) so the rename fails, then restores it in cleanup.
- Unreadable-data case: files with invalid JSON, `"version": 2`, an unknown stage, a malformed id and a duplicate id (the load checks in HLD Key flows, Start). The test compares a SHA-256 of the file before and after the start attempt.

## Environments
- Automated: the builder's Mac with the Go toolchain. `go test ./...` needs no network, no services and no extra tools.
- Manual: the same Mac with the latest stable Chrome, Safari and Firefox, Python 3 or any static file server for checklist step 4, and a second device on the same Wi-Fi for step 5. There is no CI, because nothing is hosted (constitution). Adding a free CI for the portfolio is the user's choice later.

## Not tested
- Power loss during a save: there is no NFR for it, and it can't be simulated reliably on a laptop (HLD Risks).
- Disk full: covered by the read-only-folder test, which hits the same failed-save path (AC-012.4).
- Two app instances writing the same file: an accepted risk (HLD Risks).
- Layout on phones and tablets: out of scope in the PRD.
- Screen reader output: NFR-006 asks for keyboard use and visible labels only.
