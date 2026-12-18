# jobtrack

A web page on my own laptop where I track the jobs I apply to, which stage each one is at, and when to follow up.

![The jobtrack page with made-up applications: follow-ups due at the top, then the add form and the full list](docs/screenshot.png)

## Why
Applying to several roles at once over weeks makes it easy to lose track of which employers I owe a message to. jobtrack keeps one list of applications with their stage and a follow-up date, and shows what is due today at the top of the page. It runs only on my laptop, needs no account and makes no outbound requests.

## Features
- Add an application with company, job title, link, date applied and notes
- Edit application details
- Move an application through Saved, Applied, Screening, Interviewing, Offer, Rejected and Withdrawn
- Follow-up date set 7 days ahead when an application is created in or moved to Applied, Screening, Interviewing or Offer, cleared on Saved, Rejected and Withdrawn, and editable by hand
- "Follow-ups due" list for today and overdue items
- Mark a follow-up done
- Delete an application after a confirmation
- One list of all applications, with a stage filter
- Date applied filled in automatically
- Data kept on the laptop between runs
- Starts from one command

## Requirements
Go 1.27 or later. There are no other dependencies. It is built and tested on macOS.

## Run
From the repository folder:

```
go run ./cmd/jobtrack
```

It prints the address to open, `http://127.0.0.1:4545/`. Press Ctrl-C to stop it.

To build a program you can keep:

```
go build -o jobtrack ./cmd/jobtrack
./jobtrack
```

## Flags
| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:4545` | Address to serve the page on. Only `127.0.0.1` and `localhost` are accepted |
| `-data` | `~/Library/Application Support/jobtrack/applications.json` | Data file. It is created when you add the first application |

## Tests
```
go test ./...
go test -v -run Perf ./...
```

The first runs everything. The second prints the timings below.

## Design
Plain HTML forms, no JavaScript, and only the Go standard library. Requests go from `cmd/jobtrack` (flags, Host and origin checks) to `internal/web` (pages and forms), `internal/tracker` (the rules) and `internal/store` (the JSON file).

- [Requirements](docs/product/prd.md)
- [Architecture](docs/architecture/hld.md) and [decision records](docs/architecture/adr/)
- [HTTP contract](docs/architecture/api/openapi.yaml); tests check that the routes match it and that every form refuses posts from other sites
- [Test strategy](docs/architecture/test-strategy.md) and [milestones](docs/plan/milestones.md)

## Data and privacy
- Everything is in one JSON file that only your user account can read (mode 0600). Each change is written to a new file that then replaces the old one, so a failed save leaves your data as it was.
- To back up, copy that file. There is no export.
- The app makes no outbound requests, and its pages load nothing from other sites.
- It listens on this computer only. It refuses requests addressed to any other host name, and forms sent from other sites.

## Performance
With 500 applications, 20 runs each, on an Apple M4 Pro laptop. Each change includes loading the page that follows it.

| Operation | Median | Slowest | Limit |
|---|---|---|---|
| GET / | 7.1ms | 7.9ms | 1 s |
| createApplication | 12.5ms | 16.5ms | 500 ms |
| changeApplicationStage | 11.7ms | 13.1ms | 500 ms |
| updateApplication | 12.2ms | 13.2ms | 500 ms |
| deleteApplication | 11.9ms | 14.9ms | 500 ms |
| markFollowUpDone | 13.0ms | 15.2ms | 500 ms |

## Browsers and checks
Besides the automated tests, these checks are done by hand before a release.

| Browser | Version |
|---|---|
| Chrome | Version 159.0.8154.112 (Official Build) (arm64) |
| Safari | Version 26.6.2 (21624.5.1.11.3) |
| Firefox | Version 162.0.1 (64-bit) |

| Check | Result | Date |
|---|---|---|
| 1 Wi-Fi off: every request goes to 127.0.0.1, and the console shows no error | Passed | 2026-12-18 |
| 2 keyboard: add, stage change, delete | Passed | 2026-12-18 |
| 2 keyboard: mark done | Passed | 2026-12-18 |
| 3 everyday use and error messages | Passed | 2026-12-18 |
| 4 a form on another site cannot delete | Passed | 2026-12-18 |
| 5 a phone on the same Wi-Fi cannot connect | Passed | 2026-12-18 |

For check 4, start the app, run `python3 -m http.server 8000 --bind 127.0.0.1 --directory testdata`, wait until it prints "Serving HTTP", and open `http://127.0.0.1:8000/cross-origin.html`.

## Status
The first release covers one user on one laptop: adding, staging, following up and deleting applications. It leaves out contacts, notifications, export and backup, stage history, custom stages and phone layouts.

## License
[MIT](LICENSE)
