# HLD: jobtrack

## Context
jobtrack is one Go binary that runs on the builder's Mac laptop. It serves HTML pages on 127.0.0.1, and the builder opens them in Chrome, Safari or Firefox (NFR-007). There is one user, no login, no hosting and no outbound traffic (constitution, NFR-003). All data is at most about 500 applications (A-010, NFR-001), kept in one JSON file on the laptop (ADR-001). The pages are rendered on the server and use plain HTML forms. Every change posts a form and reloads the page (AC-006.4, ADR-002), and the page has no JavaScript. The main risks are other web pages in the same browser sending requests to the local server (NFR-005) and losing data on a failed write (FR-012). The build budget is one week of evenings, and FR-007, FR-010 and FR-011 are the first to cut (brief).

## Quality goals
| Priority | Goal | NFR |
|---|---|---|
| 1 | Data never leaves the laptop: loopback-only listener, no external assets, no outbound calls | NFR-003, NFR-004 |
| 2 | No other web page can change data through the user's browser | NFR-005 |
| 3 | A saved change survives a restart, and the app never deletes data on its own | NFR-008 |
| 4 | Full page under 1 s and each change under 500 ms with 500 records | NFR-001, NFR-002 |
| 5 | Every action works by keyboard in all three macOS browsers | NFR-006, NFR-007 |

## Stack
| Concern | Choice | Why | ADR |
|---|---|---|---|
| Language | Go | Fixed by the constitution | constitution |
| Hosting | None: the binary runs on the builder's laptop | Constitution: laptop only, $0 a month | constitution |
| HTTP server and routing | Standard library net/http, ServeMux with method and path patterns | FR-013; constitution ladder step 2 | ADR-002 |
| Pages | Standard library html/template, plain HTML forms, no JavaScript | AC-006.4 allows a reload per change; auto-escaping meets AC-009.4; native forms meet NFR-006 | ADR-002 |
| Styling | One hand-written CSS file, compiled into the binary with the standard library embed package | NFR-003: no external fonts, scripts or images | ADR-002 |
| Storage | One JSON file, standard library encoding/json, replaced atomically on each change | FR-012; 500 records fit in memory (NFR-001) | ADR-001 |
| Record IDs | Standard library crypto/rand, 128-bit lowercase hex | Lets a resubmitted add form be recognized (idempotent create) | ADR-001 |
| Cross-origin and host checks | Standard library net/http CrossOriginProtection (CONFIRMED present in the installed Go by the user), plus a Host allow-list | NFR-004, NFR-005 | ADR-003 |
| Tests | Standard library testing and net/http/httptest, process tests via os/exec, a manual browser checklist | NFR-001 to NFR-008; constitution principle 2 | ADR-004 |

## Components
Four components, each one Go package. `cmd/jobtrack` is CMP-server, and `internal/web`, `internal/tracker` and `internal/store` hold the other three. Dependencies point one way: server → web → tracker → store.

```mermaid
flowchart LR
  B[Browser on the laptop] -->|HTTP on 127.0.0.1| S[CMP-server]
  S --> W[CMP-web]
  W --> T[CMP-tracker]
  T --> ST[CMP-store]
  ST -->|atomic replace| F[(applications.json)]
```
Containers: one process, one data file. The browser is the only client.

### CMP-server
Responsibility: Parses the `-addr` and `-data` flags, opens the store, listens on loopback, wraps every request in the host, cross-origin and header guard, and prints start messages and errors.
Covers: FR-012 (AC-012.3), FR-013, NFR-003, NFR-004, NFR-005
Depends on: CMP-web, CMP-tracker, CMP-store
Owns data: none

### CMP-web
Responsibility: Maps each HTTP route in `api/openapi.yaml` to a tracker call, parses and size-limits form input, and renders the list, edit and delete-confirm pages with html/template. It also serves the stylesheet.
Covers: FR-001, FR-002, FR-003, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, NFR-003, NFR-006, NFR-007
Depends on: CMP-tracker
Owns data: page templates and the stylesheet (embedded in the binary, read-only)

### CMP-tracker
Responsibility: Holds the application rules: field validation and messages, the stage list, follow-up and date-applied rules, the due list, overdue labels and list order. It also owns the stored-record check (stage in the list, id of 32 lowercase hex characters) that CMP-store runs on every record at load. It reads "today" from an injected clock.
Covers: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, FR-012 (AC-012.3), NFR-008
Depends on: CMP-store
Owns data: none (rules only; the stage list is a constant here)

### CMP-store
Responsibility: Loads the data file at start and refuses it unless it passes every load check (Key flows, Start). Keeps the applications in memory behind one mutex, and saves each change to disk before reporting success. If the save fails, it keeps the old state.
Covers: FR-012, NFR-001, NFR-002, NFR-008
Depends on: local disk, and CMP-tracker's stored-record check, which CMP-server passes in as a function when it opens the store, so CMP-store never imports CMP-tracker and there is no cycle
Owns data: `applications.json` and its in-memory copy

## Data model
There is one stored entity, Application, so no entity diagram. The file holds `{"version": 1, "applications": [...]}`. `version` lets the loader refuse a file it doesn't understand rather than misread it (AC-012.3).

| Field | Type | Rule | Source |
|---|---|---|---|
| id | string, 32 lowercase hex chars | Key. Generated with crypto/rand when the add form is rendered, sent back in a hidden field | ADR-001 |
| company | string | 1 to 200 characters after trimming | AC-001.2, AC-001.4 |
| job_title | string | 1 to 200 characters after trimming | AC-001.3, AC-001.4 |
| job_url | string, optional | Up to 2000 characters, starts with `http://` or `https://` | AC-001.4, AC-001.5 |
| date_applied | date `YYYY-MM-DD`, optional | Today or earlier when entered; set to today by FR-011 | AC-001.6, AC-011.1 |
| notes | string, optional | Up to 5000 characters. Stored as typed, except that each CRLF (`\r\n`, which browsers send for a textarea line break) is stored as LF (`\n`) before counting, so a line break counts as one character | AC-001.4 |
| stage | enum | One of the 7 stages in AC-003.1 | FR-003 |
| follow_up | date `YYYY-MM-DD`, optional | Set or cleared by FR-004 and FR-007, or by hand (FR-005) | FR-004, FR-005 |
| updated_at | RFC 3339 timestamp | Set on every change that writes the record | AC-009.1 order |

Limits count characters (Unicode code points), not bytes. Dates are calendar dates with no time zone. "Today" is the laptop's local date (A-006). Overdue days are the count of calendar days between follow_up and today (AC-006.2).

Access patterns, all served in memory. At 500 records a full scan and sort takes well under a millisecond (ASSUMED), so there are no indexes.
- By id: a map from id to record (FR-002, FR-003, FR-005, FR-007, FR-008).
- All, `updated_at` newest first, ties broken by id (FR-009). Same, filtered by stage (FR-010).
- Due: `follow_up` on or before today, oldest first, ties broken by company (FR-006).

Retention: a record stays until the user deletes it (AC-008.2, NFR-008). No code path removes records by age.
Personal data: company and notes, which may name recruiters (brief risks), live only in the data file. The file has mode 0600 and its folder 0700, it is not encrypted (accepted in the brief), and it is kept until the user deletes the record. Logs never contain field values.

```mermaid
stateDiagram-v2
  state FollowUpSet {
    Applied
    Screening
    Interviewing
    Offer
  }
  state FollowUpCleared {
    Saved
    Rejected
    Withdrawn
  }
  [*] --> Applied: default on add
  [*] --> FollowUpCleared: Saved chosen on add
  FollowUpSet --> FollowUpCleared: AC-004.2
  FollowUpCleared --> FollowUpSet: AC-004.1 and AC-011.1
  FollowUpSet --> FollowUpSet: AC-004.1
  FollowUpCleared --> FollowUpCleared: AC-004.2
```
Stages: any stage can move to any other (AC-003.2). Landing in FollowUpSet sets the follow-up date to today + 7, and landing in FollowUpCleared clears it. Picking the current stage changes nothing (AC-004.3).

## Key flows
Three pages: the list page `/` (add form, due list, filter, all applications), the edit page and the delete-confirm page.

```mermaid
flowchart LR
  L[List page] -->|Edit link| E[Edit page]
  E -->|Save details or follow-up| L
  L -->|Delete link| D[Delete confirm page]
  D -->|Confirm| L
  D -->|Cancel| L
  L -->|Add, stage change, mark done| L
```
Screen flow: every successful form post redirects to the list page (303), keeping the stage filter.

1. **Add an application (Journey 1).** GET `/` renders the add form with a fresh id. POST `/applications` goes through the guard, then CMP-web parses the form. CMP-tracker validates it (AC-001.2 to AC-001.6) and applies the follow-up and date-applied rules for the chosen stage (AC-004.1, AC-004.2, AC-011.1). CMP-store saves it, and the response is a 303 to `/`. A validation error returns 422 with the list page, the message, and the add form still holding what the user typed. If the id already exists, the request is a resubmission: 303 with no change.
2. **Change stage, edit, follow-up, mark done (Journeys 2 and 3).** These are form posts to `/applications/{id}/...`. CMP-tracker looks up the record, applies the rule (FR-003, FR-004, FR-005, FR-007, FR-011) and passes the changed record to CMP-store. Picking the current stage writes nothing (AC-004.3). If the id is gone, the response is 404 with a freshly rendered list page and "Application not found" (AC-002.3, AC-003.4, AC-005.4, AC-007.3).
3. **Delete (FR-008).** GET `/applications/{id}/delete` shows "Delete {company}, {job title}? This cannot be undone." with a Confirm button (POST) and a Cancel link back to `/`. Nothing changes until Confirm (AC-008.1, AC-008.3).
4. **Start (FR-013).** CMP-server opens the store. CMP-store refuses a file that exists but fails any load check: it isn't valid JSON, has an unknown key or trailing data, has a version other than 1, has a record that fails CMP-tracker's stored-record check (unknown stage, malformed id), or has two records with the same id (CMP-store checks this itself). On refusal CMP-server prints "Cannot read stored data: {reason}", exits 1, and nothing writes the file (AC-012.3). A missing file means a first run and an empty list. It then listens on the address. If the address is in use, it prints "Address {address} is already in use" and exits 1 (AC-013.2). Otherwise it prints the page address (AC-013.1).

Every save follows the same path (FR-012):
```mermaid
sequenceDiagram
  participant B as Browser
  participant W as CMP-web
  participant T as CMP-tracker
  participant S as CMP-store
  participant F as applications.json
  B->>W: POST form (guard passed)
  W->>T: change(id, input)
  T->>S: Mutate(apply rule to a copy)
  S->>F: write temp file, fsync, rename over old file
  alt write succeeds
    S-->>T: ok, swap in the new copy
    T-->>W: ok
    W-->>B: 303 to the list page
  else write fails
    S-->>T: save error, in-memory state unchanged
    T-->>W: save error
    W-->>B: 500 page with "Could not save your change" and the old values
  end
```
Save path: the in-memory state changes only after the file is safely replaced, so the page never shows a change that isn't on disk (AC-012.2, AC-012.4).

## Cross-cutting
- Errors: there is one error shape. The failing page is re-rendered with the HTTP status from the contract and the message in a single paragraph `p#error` with `role="alert"` at the top. Statuses: 422 for any rule in FR-001, FR-002, FR-003 or FR-005 (one message, the first rule that fails, in AC order), 404 "Application not found", 500 "Could not save your change", 403 "Forbidden" for a failed guard, 413 "Request too large". Messages are word for word from the PRD. The guard and 413 messages are ASSUMED.
- Config and secrets: there are no secrets (no accounts, keys or services). `-addr` defaults to `127.0.0.1:4545` (ASSUMED: avoids the common 8080 and 3000). Any non-loopback host is refused at start (NFR-004). `-data` defaults to `jobtrack/applications.json` under the macOS user config folder from os.UserConfigDir (ASSUMED: the same file whatever folder the app starts in).
- Observability: log/slog text lines on stderr for start, stop and each failed save (with the OS error). Requests and field values are not logged, because notes may hold personal details. No metrics or traces, since no NFR asks for them.
- Security:
  - Loopback only: the listener binds 127.0.0.1 (NFR-004).
  - Host allow-list: every request's Host must be `127.0.0.1:{port}` or `localhost:{port}`, which blocks DNS rebinding (NFR-004, NFR-005).
  - Cross-origin check: every POST passes the cross-origin check from ADR-003 (NFR-005).
  - Response headers: `Content-Security-Policy: default-src 'none'; style-src 'self'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'` and `X-Content-Type-Options: nosniff` (NFR-003, AC-009.4).
  - Page icon: every page head has a `link rel="icon" href="data:,"` element, an empty icon embedded in the page, so browsers don't request `/favicon.ico` and the Network tab shows no failed request (manual checklist step 1). `img-src data:` is in the CSP only so the browser may use that icon without a console error; it allows images embedded in the page and nothing fetched from anywhere, so NFR-003 still holds.
  - Input: every POST body, on all six POST operations including markFollowUpDone and deleteApplication, is capped at 128 KiB (131,072 bytes) as sent on the wire and answers 413 over it, and every field is validated in CMP-tracker. ASSUMED, derived from the encoded size: forms arrive as application/x-www-form-urlencoded, so one code point can take up to 12 bytes (4 UTF-8 bytes, each sent as `%XX`). The four text fields at the AC-001.4 limits (200 + 200 + 2000 + 5000 = 7,400 code points) are at most 88,800 bytes. Field names, the id, stage, dates and filter add under 1 KiB. A valid form at the limits therefore stays under 90,000 bytes, which leaves about 40 KB of headroom under the cap.
  - Path ids that are not 32 hex characters return 404.
  - Job links use `target="_blank" rel="noopener noreferrer"` (AC-009.3).

## Deployment
It runs in one place: the builder builds it with `go build ./cmd/jobtrack` (or runs it with `go run ./cmd/jobtrack`) and starts it from a terminal on the laptop, where it serves until Ctrl-C. There is no other environment.

## Risks
- Disk loss loses the whole search history, because there is no backup (product Q-001 is open). Accepted for now. The data file is plain JSON, so copying it by hand is a backup.
- Two copies of the app started with different `-addr` values against the same data file would overwrite each other's changes. Accepted: one user, and the default address fails the second start (AC-013.2).
- Power loss right after a save: Go's File.Sync uses F_FULLFSYNC on macOS (CONFIRMED by the user in the Go source, `src/internal/poll/fd_fsync_darwin.go`), so the temp file's bytes reach the disk before the rename. The rename itself is not flushed, so power loss in that window leaves the previous file, whole, and loses only that one change. Accepted: no NFR covers power loss, and AC-012.2 is about stopping and restarting the app.
- A browser that sends neither `Sec-Fetch-Site` nor `Origin` on a cross-site POST would get past the check (UNVERIFIED for current Chrome, Safari and Firefox). Mitigation: the NFR-007 browser run includes a cross-origin form test page.
- One week of evenings: FR-007, FR-010 and FR-011 are cut first (brief). The components don't change if they are cut.
