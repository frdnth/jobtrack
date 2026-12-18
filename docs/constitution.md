<!-- groundplan template: constitution · you write this once per app; every agent reads it, none may write it -->
# Constitution: jobtrack

## Purpose
A job-hunt tracker for my own job search, and a public portfolio piece later. Done means I use it for my own applications every day for a week, and the repo is presentable to show employers.

## Fixed choices
- Language: Go
- Interface: a web page I open in my browser on the laptop (localhost)
- One user: me
- Runs on my laptop only; nothing hosted

## Principles
1. The simplest design that meets the PRD wins. Climb this ladder and stop at the first rung that holds:
   1. Does it need to exist? If no FR or NFR asks for it, leave it out.
   2. Does the standard library do it?
   3. Does a dependency already chosen do it?
   4. Only then: new code or a new dependency, with an ADR.
2. Every requirement is testable, and every test case traces to a requirement.
3. Never guess. A fact is CONFIRMED (you or an approved doc said it), ASSUMED (with an A- entry saying why), or UNKNOWN (with a Q- entry asking it).
4. Name libraries, not versions. Write UNVERIFIED next to anything that can't be checked offline.

## Limits
- Budget: $0 a month: it runs on my own laptop with free tools only
- Time: 1 week of evenings to build, after the docs are approved

## Out of bounds
- Paid services, paid APIs, API keys, hosting or domains
- Accounts, sign-up or cloud sync
