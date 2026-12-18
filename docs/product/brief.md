# Brief: jobtrack

## One-liner
A web page on my own laptop where I track the jobs I apply to, which stage each one is at, and when to follow up, so no application goes quiet because I forgot it.

## Problem
I am running my own job search and apply to several roles at once, over weeks. Each application has a stage (applied, interviewing, and so on) and a point at which I should follow up. If I don't write these down, I lose track of which employers I owe a message to. The cost is a missed follow-up on a role I wanted. Today I track my applications in a spreadsheet; what goes wrong with it is not stated.

## Users
- Primary: me, a person running a job search who applies to several roles a week and needs one place to see each application's stage and next follow-up date. There is no second user.

## Purpose
Real use first, portfolio second. I use it for my own applications, and later the repo is shown to employers. "Worth it" means two things: I use it every day for a week without going back to another tool, and the repo is presentable (README, docs, clean code).

## Solution
A single-user web page served on my laptop and opened in my browser. I add an application with company, job title, link and notes, and move it through stages from Saved to Offer, Rejected or Withdrawn. A move to Applied, Screening, Interviewing or Offer sets a follow-up date 7 days ahead, a move to Saved, Rejected or Withdrawn clears it, and I can change the date by hand. The top of the page lists the follow-ups that are due today or overdue. Everything stays on the laptop.

## Success criteria
- I use jobtrack for my own applications every day for 7 days after it is built (CONFIRMED)
- The repo is presentable to show employers: README and product docs are complete and match what the app does (CONFIRMED)
- Within the first month, every application I send has a record in jobtrack within 1 day of sending, checked against my own sent-application list (ASSUMED)

## Constraints
- Language: Go
- Interface: a web page opened in my browser on the laptop (localhost)
- One user; runs on my laptop only; nothing hosted
- Budget: $0 a month; free tools only
- Time: 1 week of evenings to build, after the docs are approved
- No accounts, sign-up, cloud sync, paid services, paid APIs, API keys, hosting or domains

## Out of scope
- Recruiter and contact records: the request is about stages and follow-ups, and contacts add personal data about other people.
- Reminders outside the page (notifications, email, calendar files): they need extra permissions or services, and the page is enough for a first release.
- Export, import and backup: not asked for; see Q-001.
- Stage history, charts and statistics: not needed to see the current stage and the next follow-up.
- Multiple users, login and sync: ruled out by the constitution.

## Risks
- Reminders show only when the page is open: if I don't open it, a follow-up is missed anyway. A daily-use habit is part of the success criteria for this reason.
- Data exists only on one laptop with no export or backup: a lost or failed disk loses the whole search history.
- Notes may hold personal details about recruiters: the data stays on the laptop and the app makes no outbound requests, but it is not encrypted.
- One week of evenings is short for 13 requirements: the Should items (FR-007, FR-010, FR-011) are the first to cut.
