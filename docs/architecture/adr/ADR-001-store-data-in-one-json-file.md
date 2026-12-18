# ADR-001: Store data in one JSON file
Status: Accepted
Date: 2026-12-10

## Context
FR-012 requires every application to survive a restart. AC-012.2 says each change must be on disk before it is confirmed, and AC-012.3 says unreadable data makes the app refuse to start without touching the file. AC-012.4 says a failed save shows the old values. The data is one entity, Application, with at most about 500 records (A-010, NFR-001), so it is far below 1 MB in normal use and 3.7 MB at the field limits. The constitution's ladder asks for the standard library before any dependency. The user chose this option on 2026-12-10.

## Options
- One JSON file, rewritten atomically on each change (encoding/json, os): no dependency, a human-readable file the user can copy as a backup, and 500 records fit in memory, so filtering and sorting are trivial. / Every change rewrites the whole file. There is no SQL to show in the portfolio, and the code must get temp file, fsync and rename right.
- SQLite through a pure-Go driver (modernc.org/sqlite): a transaction per change, SQL and migrations to show in the portfolio. / One third-party dependency, a schema and migrations to write in a 1-week build, and a binary file.
- SQLite through a cgo driver (mattn/go-sqlite3): the most widely used driver. / Needs a C toolchain to build, plus everything the pure-Go option costs.

## Decision
One JSON file, `{"version": 1, "applications": [...]}`. CMP-store loads it into memory at start and applies each change to a copy. It writes the copy to a temp file in the same folder, fsyncs it and renames it over the old file, and only then swaps the copy in. The deciding reason is the constitution's ladder: the standard library meets FR-012 and NFR-001 at this size.

Record ids are 128-bit random hex from crypto/rand. The add form carries its id in a hidden field, so a resubmitted form finds the id already stored and changes nothing. That makes create idempotent.

## Consequences
- The whole store fits in memory, and every read is a scan of at most about 500 records. No indexes or queries to write.
- Each change rewrites the full file. At the 500-record target that is well inside NFR-002's 500 ms (ASSUMED; the timed test in the test strategy checks it).
- A missing file means a first run. A file that exists stops the start (AC-012.3) when it isn't valid JSON, has an unknown key or trailing data, has a version other than 1, has a record with an unknown stage or a malformed id, or has a duplicate id. CMP-store runs these checks; the per-record check (stage, id) belongs to CMP-tracker and is passed to CMP-store as a function at open (HLD Key flows, Start). Loading never writes.
- The file and its folder are created with modes 0600 and 0700, because notes may hold personal details.
- Two processes writing the same file would lose each other's changes. There is no file lock (risk accepted in the HLD).
- If the format changes later, bump `version` and add a load step for the old version.
