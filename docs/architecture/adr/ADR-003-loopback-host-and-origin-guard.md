# ADR-003: Loopback listener with Host and cross-origin guard
Status: Accepted
Date: 2026-12-10

## Context
NFR-004: only the laptop itself may connect. NFR-005: a change request coming from a page on another origin must be rejected. A server on localhost can still be reached by any web page open in the user's browser, through form posts (CSRF). It can also be reached through DNS rebinding, where an attacker's domain resolves to 127.0.0.1, its Origin and Host match each other, and it can then read pages full of personal data. There is no login, so there is no session to tie a CSRF token to. The PRD fixes the goal but not the mechanism, so I proposed one, and the user accepted it on 2026-12-10. The user confirmed in the installed Go toolchain's source that net/http has CrossOriginProtection (`src/net/http/csrf.go`), so no hand-written version is needed.

## Options
- Bind 127.0.0.1, check Host against an allow-list, and run net/http's CrossOriginProtection on every POST: stateless, no tokens in forms, standard library only, and it blocks both CSRF and DNS rebinding. / Relies on browsers sending `Sec-Fetch-Site` or `Origin` on cross-site POSTs (UNVERIFIED for every current version of the three browsers; manual checklist step 4 checks it). Requests from non-browser tools such as curl, which send neither header, are allowed.
- Synchronizer CSRF tokens: a random token in every form, checked on POST. / Needs a per-process secret and a hidden field in every form, and it doesn't stop DNS-rebinding reads. A Host check is still needed.
- SameSite cookies: no form changes. / There are no cookies to mark (no session), so one would have to be added just for this. SameSite treats all localhost ports as the same site, so another local dev server could still post.

## Decision
The first option, all in CMP-server:
1. Listen only on a loopback address. A non-loopback `-addr` is refused at start (NFR-004).
2. For every request, Host must equal `127.0.0.1:{port}` or `localhost:{port}`. Otherwise the response is 403 "Forbidden" and nothing else runs.
3. Every POST goes through net/http's CrossOriginProtection (CONFIRMED present by the user). The cases the integration tests pin down, as I understand its rule:
   - `Sec-Fetch-Site` is `same-origin` or `none`: allow.
   - `Sec-Fetch-Site` has any other value: reject.
   - `Sec-Fetch-Site` is missing and `Origin` is present: allow only if its host equals the request Host.
   - Both headers are missing: allow (not a browser).
   A rejected POST gets the contract's 403 "Forbidden" page, and no data changes. If the library's behavior differs from a case above, the test fails and the case is raised as a design change, not patched by hand.
4. Every response sets `frame-ancestors 'none'` in its CSP, so other sites can't frame the delete button.

## Consequences
- No tokens in templates, and the forms stay plain. No hand-written cross-origin code to maintain.
- NFR-005 is tested by posting with `Origin: http://evil.example` and with `Sec-Fetch-Site: cross-site` and checking that the data file is unchanged.
- Opening the app as `http://[::1]:4545` fails the Host check. Use the printed address.
- If a browser is found to send neither header on a cross-site POST, add synchronizer tokens on top. That changes only templates and CMP-server.
