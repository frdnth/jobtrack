# Milestones: jobtrack

## Approach
Every milestone is a slice the builder can run and demo in the browser, through CMP-server, CMP-web, CMP-tracker and CMP-store. Order is risk first, then dependency. M1 is the thinnest working slice: add an application, keep it on disk across restarts, and refuse foreign-origin posts. It holds the two risks the HLD names (save path and cross-origin guard) so every later route is built behind them.
- M1 to M3 build every Must FR. M4 is the Must release check (guard test over all routes, labels, README, browser runs). M5 holds FR-007, FR-010 and FR-011, the Should FRs, which the brief cuts first: it is after the target.
- No Could FRs exist in the PRD.
- Estimates (estimate, not a promise): M1 about 15 h, M2 about 9 h, M3 about 12 h, M4 about 6 h including the browser runs, M5 about 10 h. Must work is about 40 h and everything about 50 h, against about 21 h in the constitution (1 week of evenings, read as 7 evenings of 3 h, ASSUMED). On that reading the target falls inside M2. The user answered Q-004: build in order and continue after the target.
- The milestones form a straight line, so there is no diagram.

## Milestones
| ID | Goal (what you can demo) | FRs | Operations | Depends on |
|---|---|---|---|---|
| M1 | Start the app, add an application in the browser, see it listed with its follow-up date, restart and find it still there; a foreign-origin post gets 403 | FR-001, FR-004, FR-009, FR-012, FR-013 | listApplications, createApplication, getStylesheet | — |
| M2 | Move an application to another stage and see its follow-up date reset or clear; the "Follow-ups due" list shows overdue items oldest first | FR-003, FR-004, FR-006 | changeApplicationStage, listApplications | M1 |
| M3 | Edit an application's details and follow-up date, and delete one through the confirmation page | FR-002, FR-005, FR-008 | showEditApplication, updateApplication, setFollowUpDate, showDeleteConfirmation, deleteApplication | M2 |
| M4 | A fresh clone builds and runs from the README; guard, label and browser checks pass for every Must page and route | none | none | M3 |
| M5 | After the target: mark a due follow-up done, filter the list by stage, see date applied filled in | FR-007, FR-010, FR-011 | markFollowUpDone, listApplications | M4 |

## Risks to the plan
- The Must work is about twice the time limit: the plan keeps the order, so stopping at any milestone leaves a working app. The user chose to build in order and continue after the target (Q-004), so the time limit is not extended and no Must FR is cut.
- net/http CrossOriginProtection may differ from the four cases in ADR-003: TC-M1-22 runs in M1, so a mismatch shows up on day one and goes back to Architecture as a design change.
- The failed-save test relies on a read-only folder (chmod 0500): it is in M1 with the store, so a wrong save path is found before other routes use it.
- Date rules break at month end, leap day and DST: M1 and M2 unit tests pin the clock to 2028-02-22 and 2028-02-29 style dates.
- Browser checks are manual and can be skipped: they are TC-M4-05 to TC-M4-09 and are in M4's Done when.
- M4 and M5 touch README.md, so it must match the app after M5: M5-T07 updates it.
