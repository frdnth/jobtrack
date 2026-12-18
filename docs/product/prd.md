# PRD: jobtrack

## Summary
jobtrack is a web page on the builder's laptop for tracking their own job applications. Each application has a company, job title, stage and follow-up date. Moving an application to Applied, Screening, Interviewing or Offer sets the follow-up date 7 days ahead (Saved, Rejected and Withdrawn clear it), and the top of the page lists follow-ups that are due today or overdue. The first release covers adding, editing, staging, following up and deleting applications for one user, with data kept on the laptop. Success is the builder using it daily for 7 days on their own applications, with a presentable repo.

## Goals
- Show the current stage of every application in one list (brief: use it daily for 7 days).
- Show which follow-ups are due today or overdue, so none is forgotten (brief: record every sent application within 1 day).
- Keep all data on the laptop and make no outbound requests (brief: constraints, no accounts or cloud).
- Ship with a README and docs that match the app (brief: presentable repo).

## Users and roles
- Job seeker (the builder): one person running their own search. May add, edit, move, follow up and delete any application. There is no login and no other role.

## User journeys

### Journey 1: Log a new application
1. The user opens the page.
2. The user fills in company and job title, optionally the job URL, date applied and notes, and keeps or changes the stage (default Applied).
3. The user submits.
4. The application appears in the list with a follow-up date 7 days from today (no date if the stage is Saved, Rejected or Withdrawn).

Failure path: company or job title is empty, or a value is too long. The page shows the message from AC-001.2 to AC-001.6, creates nothing, and keeps what the user typed.

### Journey 2: Daily check
1. The user opens the page.
2. The user reads the "Follow-ups due" list, oldest date first.
3. The user contacts the employer outside the app.
4. The user marks the follow-up done; the date moves 7 days ahead and the application leaves the due list.

Failure path: nothing is due. The page shows "No follow-ups due".

### Journey 3: Update after a reply
1. The user finds the application in the list, using the stage filter if needed.
2. The user changes its stage, for example from Applied to Interviewing.
3. The follow-up date resets to 7 days from today, or clears if the new stage is Saved, Rejected or Withdrawn.
4. The user edits the follow-up date or notes if needed.

Failure path: the application was deleted in another browser tab. The page shows "Application not found" and refreshes the list.

## Functional requirements

### FR-001 Add an application [Must]
The system shall let the user add an application with a company, job title and stage, and optionally a job URL, date applied and notes.
- AC-001.1 WHEN the user submits the add form with a company and a job title, THE system SHALL create the application with the chosen stage (default Applied) and show it in the list.
- AC-001.2 IF company is empty or only spaces, THEN THE system SHALL create no record and show "Company is required".
- AC-001.3 IF job title is empty or only spaces, THEN THE system SHALL create no record and show "Job title is required".
- AC-001.4 IF a field is over its limit (Company 200, Job title 200, Job URL 2000, Notes 5000 characters), THEN THE system SHALL create no record and show "{field} is too long; the limit is {limit} characters".
- AC-001.5 IF a job URL is given and does not start with http:// or https://, THEN THE system SHALL create no record and show "Job URL must start with http:// or https://".
- AC-001.6 IF a date applied is given and is not a valid date in YYYY-MM-DD form or is later than today, THEN THE system SHALL create no record and show "Date applied must be a valid date, today or earlier".
- AC-001.7 WHEN the user submits the add form with every field at its limit in AC-001.4 (7,400 characters in all), whatever characters they are, including emoji and CJK text, THE system SHALL create the application and show it in the list.

### FR-002 Edit application details [Must]
The system shall let the user change the company, job title, job URL, date applied and notes of an existing application.
- AC-002.1 WHEN the user saves changed details, THE system SHALL store the new values and show them in the list.
- AC-002.2 IF a changed value breaks a rule in AC-001.2 to AC-001.6, THEN THE system SHALL show that rule's message and keep the stored values unchanged.
- AC-002.3 IF the application no longer exists when the user saves, THEN THE system SHALL show "Application not found" and refresh the list.
- AC-002.4 WHEN the user saves changed details with every field at its limit in AC-001.4, whatever characters they are, THE system SHALL store the new values and show them in the list.

### FR-003 Change an application's stage [Must]
The system shall let the user move an application to any stage from a fixed list.
- AC-003.1 THE system SHALL offer exactly these stages: Saved, Applied, Screening, Interviewing, Offer, Rejected, Withdrawn.
- AC-003.2 WHEN the user picks a different stage for an application, THE system SHALL store the new stage and show it in the list, from any stage to any stage.
- AC-003.3 IF a requested stage is not in the list in AC-003.1, THEN THE system SHALL leave the stage unchanged and show "Unknown stage: {stage}".
- AC-003.4 IF the application no longer exists when the user changes its stage, THEN THE system SHALL show "Application not found" and refresh the list.

### FR-004 Set the follow-up date when the stage changes [Must]
The system shall set or clear an application's follow-up date whenever the application is created in, or moved to, a stage.
- AC-004.1 WHEN an application is created in, or moved to, Applied, Screening, Interviewing or Offer, THE system SHALL set its follow-up date to 7 days after today, replacing any earlier date.
- AC-004.2 WHEN an application is created in, or moved to, Saved, Rejected or Withdrawn, THE system SHALL clear its follow-up date.
- AC-004.3 WHEN the user picks the stage the application is already in, THE system SHALL leave its follow-up date unchanged.
- AC-004.4 IF a stage change is rejected under AC-003.3 or AC-003.4, THEN THE system SHALL leave the follow-up date unchanged.

### FR-005 Edit or clear a follow-up date [Must]
The system shall let the user set, change or clear an application's follow-up date by hand.
- AC-005.1 WHEN the user enters a follow-up date and saves, THE system SHALL store it and show it in the list.
- AC-005.2 WHEN the user clears the follow-up date and saves, THE system SHALL store no follow-up date and remove the application from the due list.
- AC-005.3 IF the entered follow-up date is not a valid date in YYYY-MM-DD form, THEN THE system SHALL keep the earlier value and show "Follow-up date must be a valid date (YYYY-MM-DD)".
- AC-005.4 IF the application no longer exists when the user saves, THEN THE system SHALL show "Application not found" and refresh the list.

### FR-006 Show follow-ups that are due [Must]
The system shall show a list of applications whose follow-up date is today or earlier.
- AC-006.1 WHEN the page loads or reloads, THE system SHALL show a "Follow-ups due" list of every application with a follow-up date on or before today, oldest date first, with company, job title, stage and follow-up date.
- AC-006.2 WHILE an application's follow-up date is before today, THE system SHALL label it "Overdue by {days} days" ("Overdue by 1 day" when {days} is 1).
- AC-006.3 IF no application has a follow-up date on or before today, THEN THE system SHALL show "No follow-ups due" in place of the list.
- AC-006.4 WHEN an application is added, edited, moved, marked done or deleted, THE system SHALL show a due list that reflects the change, on the page shown after the change.

### FR-007 Mark a follow-up done [Should]
The system shall let the user mark an application's follow-up as done.
- AC-007.1 WHEN the user marks done the follow-up of an application in Applied, Screening, Interviewing or Offer, THE system SHALL set its follow-up date to 7 days after today and remove it from the due list.
- AC-007.2 WHEN the user marks done the follow-up of an application in Saved, Rejected or Withdrawn, THE system SHALL clear its follow-up date and remove it from the due list.
- AC-007.3 IF the application no longer exists when the user marks it done, THEN THE system SHALL show "Application not found" and refresh the list.

### FR-008 Delete an application [Must]
The system shall let the user permanently delete an application after confirming.
- AC-008.1 WHEN the user chooses Delete on an application, THE system SHALL ask "Delete {company}, {job title}? This cannot be undone." and change nothing until the user answers.
- AC-008.2 WHEN the user confirms, THE system SHALL remove the application permanently and remove it from the list and the due list.
- AC-008.3 WHEN the user cancels, THE system SHALL keep the application unchanged.
- AC-008.4 IF the application no longer exists when the user confirms, THEN THE system SHALL show "Application not found" and refresh the list.

### FR-009 List all applications [Must]
The system shall show all applications in one list with their stage and dates.
- AC-009.1 WHEN the page loads, THE system SHALL list every application with company, job title, stage, date applied and follow-up date, most recently changed first.
- AC-009.2 IF there are no applications, THEN THE system SHALL show "No applications yet" in place of the list.
- AC-009.3 WHERE an application has a job URL, THE system SHALL show its company as a link that opens that URL in a new browser tab.
- AC-009.4 THE system SHALL show company, job title and notes as plain text, so markup typed into them appears literally and is not run.

### FR-010 Filter the list by stage [Should]
The system shall let the user show only the applications in one stage.
- AC-010.1 WHEN the user picks a stage in the filter, THE system SHALL list only applications in that stage.
- AC-010.2 WHEN the user picks "All stages", THE system SHALL list every application.
- AC-010.3 IF no application is in the picked stage, THEN THE system SHALL show "No applications in {stage}".
- AC-010.4 THE system SHALL show the due list the same way whichever filter is picked.

### FR-011 Fill in the date applied [Should]
The system shall fill in an empty date applied when an application reaches a stage that means it was sent.
- AC-011.1 WHEN an application with an empty date applied is created in, or moved to, Applied, Screening, Interviewing or Offer, THE system SHALL set its date applied to today.
- AC-011.2 WHEN an application that already has a date applied changes stage, THE system SHALL leave the date applied unchanged.

### FR-012 Keep data between runs [Must]
The system shall keep all applications on the laptop's disk between runs.
- AC-012.1 WHEN the app is stopped and started again, THE system SHALL show every application with the same details as before.
- AC-012.2 WHEN an add, edit, stage change, follow-up change, mark-done or delete succeeds, THE system SHALL have saved it to disk before confirming it, so the change is still there after the app is stopped and started right away.
- AC-012.3 IF the stored data cannot be read at start, THEN THE system SHALL refuse to start, print "Cannot read stored data: {reason}", exit with a non-zero status, and leave the stored data unmodified.
- AC-012.4 IF a change cannot be saved to disk, THEN THE system SHALL show "Could not save your change" and show the values from before the change.

### FR-013 Start the app [Must]
The system shall start from one command and serve its page on the laptop.
- AC-013.1 WHEN the user starts the app, THE system SHALL print the address of the page and serve the page at that address.
- AC-013.2 IF the address is already in use, THEN THE system SHALL print "Address {address} is already in use" and exit with a non-zero status.

## Non-functional requirements
- NFR-001 Performance: with 500 applications stored, the page shows the full list and due list in under 1 second on the builder's laptop, measured by a timed test with 500 seeded records (ASSUMED)
- NFR-002 Responsiveness: with 500 applications stored, each add, edit, stage change, mark-done or delete shows its result in under 500 ms, measured by a timed test (ASSUMED)
- NFR-003 Privacy: the app makes no outbound network requests, and the page loads no external scripts, fonts or images, measured by running the app and page with the network disabled and by checking the page's requests in the browser's developer tools (CONFIRMED: constitution rules out cloud sync, accounts and paid services)
- NFR-004 Security: the app accepts connections only from the laptop itself, measured by a connection attempt from a second device on the same network being refused (CONFIRMED: constitution fixes localhost and laptop only)
- NFR-005 Security: the app rejects any change request that comes from a web page on another origin, measured by a test that sends a change request with a foreign Origin header and checks that no data changes (ASSUMED)
- NFR-006 Accessibility: add, stage change, mark-done and delete can all be done with the keyboard alone, and every form field has a visible label, measured by a manual keyboard-only run-through checklist (ASSUMED)
- NFR-007 Compatibility: the page works in the latest stable Chrome, Safari and Firefox on macOS, measured by running the acceptance checks in each (CONFIRMED: the user uses these three browsers)
- NFR-008 Retention: the app never deletes an application on its own; only AC-008.2 removes one, measured by a test that restarts the app with records dated 2 years back and checks that all are kept (ASSUMED)

## Edge cases
| Situation | Expected behavior | Ref |
|---|---|---|
| Same company and job title entered twice | Both records are kept, no warning | AC-001.1 |
| Page left open past midnight | Due list updates at the next load or the next change | AC-006.1, AC-006.4 |
| Application deleted in another tab, then edited, moved, marked done or deleted again here | "Application not found" and the list refreshes | AC-002.3, AC-003.4, AC-005.4, AC-007.3, AC-008.4 |
| User picks the stage the application is already in | Nothing changes, follow-up date kept | AC-004.3 |
| Overdue application is moved to Rejected | Follow-up date clears and it leaves the due list | AC-004.2, AC-006.1 |
| User sets a follow-up date by hand on a Rejected application | Date is kept and the application shows in the due list once due | AC-005.1, AC-006.1 |
| Notes or company contain markup such as a script tag | Shown as plain text, nothing runs | AC-009.4 |
| Stored data is damaged or unreadable | App refuses to start and leaves the data untouched | AC-012.3 |
| Disk full or write fails during a change | "Could not save your change", old values shown | AC-012.4 |
| Address already in use at start | Message printed and app exits with non-zero status | AC-013.2 |
| Application moved straight from Saved to Interviewing | Date applied set to today if empty, follow-up date 7 days ahead | AC-004.1, AC-011.1 |

## Out of scope
- Recruiter and contact records, salary and location fields: not needed for stages and follow-ups, and contacts add personal data about other people.
- Reminders outside the page (notifications, email, calendar files): need permissions or services, and the page list is enough for a first release.
- Export, import and backup: not asked for; see Q-001 in HANDOFF.md.
- Stage history, timelines, charts and statistics: not needed to see the current stage and next follow-up.
- Custom stages, a board view with drag and drop, and per-stage follow-up intervals: a fixed list and one 7-day interval are the simplest design that meets the request.
- Archive, trash and undo: delete after confirm was chosen.
- Login, multiple users, sync and hosting: ruled out by the constitution.
- Importing from job boards or reading job pages: needs outside services and adds scope.
- Layout for phones and tablets: the page is used on the laptop only.

## Assumptions
- A-001 The stage list is the seven stages in AC-003.1, and any stage can move to any other: the user named stages but gave no list, and a free move avoids rules to build and test.
- A-002 A new application's stage defaults to Applied: the request is about jobs the user applies to, and Saved is available when they have not applied yet.
- A-003 (CONFIRMED by the user, 2026-12-10) The follow-up date is cleared for Saved, Rejected and Withdrawn: the user chose a 7-day date on each stage change, and a reminder for a job not yet applied to or already closed would be noise. The date can still be set by hand.
- A-004 The fields are company, job title, job URL, date applied, notes, stage and follow-up date: the smallest set that meets the request, and it keeps personal data about other people out.
- A-005 Field limits are Company 200, Job title 200, Job URL 2000 and Notes 5000 characters: the user gave none, and these are well above normal use.
- A-013 The limits in A-005 count Unicode characters (code points), not bytes, so a field of 5000 emoji is within its limit: the limit is about what the user types, not how it is sent or stored. Added after C-01.
- A-006 "Today" is the laptop's local calendar date: one user on one laptop, so the laptop's time zone is the user's.
- A-007 The list is ordered most recently changed first: the user gave no order, and recent work is what they return to.
- A-008 Duplicate company and title pairs are allowed: the user may apply to the same role twice after a rejection, and a warning adds a rule to build.
- A-009 Marking a follow-up done moves the date 7 days ahead: it reuses the interval the user chose, and the date can be edited.
- A-010 The target size is 500 applications, with the timings in NFR-001 and NFR-002: the user gave no numbers, and 500 is far above what one job search produces.
- A-011 A follow-up date may be set in the past by hand: it shows as overdue at once, which is what the user would expect.
- A-012 (CONFIRMED by the user, 2026-12-10) Chrome, Safari and Firefox on macOS are the supported browsers: the user named these three as the ones they use, and the app runs on a Mac laptop.

## Dependencies
- The builder's laptop and a current web browser. No external service, account or paid tool.

## Release criteria
- Every Must and Should FR passes its acceptance criteria.
- NFR-001 and NFR-002 are measured with 500 seeded records and the timings are written down.
- NFR-003 to NFR-005 pass their checks, with the results written down.
- The README matches readme-draft.md and what the app does, so the repo can be shown to an employer.

## Changelog
- 2026-12-10: First draft from the idea and the user's answers on follow-up dates (auto 7 days, editable), reminders (on-page list) and deleting (confirm, then permanent).
- 2026-12-10: Revision after review. AC-006.4: removed "without a page reload", since a reload after each change is fine. A-003, A-012 and NFR-007 marked CONFIRMED.
- 2026-12-17: Review fixes C-01 and C-02. Added AC-001.7, AC-002.4 and A-013 (limits count characters; input at the limits in any script is accepted). Summary, Journey 1 and the README and brief wording now match FR-004 (follow-up date cleared on Saved, Rejected and Withdrawn).
