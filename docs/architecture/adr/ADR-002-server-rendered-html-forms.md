# ADR-002: Server-rendered HTML forms with no JavaScript
Status: Accepted
Date: 2026-12-10

## Context
The interface is a web page on localhost (constitution). AC-006.4 accepts a page reload after each change. AC-009.4 requires markup in fields to appear as plain text. NFR-006 requires keyboard-only use and visible labels, and NFR-007 requires the latest Chrome, Safari and Firefox. NFR-003 forbids external scripts, fonts and images. The build budget is one week of evenings. The user chose this option on 2026-12-10.

## Options
- Server-rendered pages with html/template and plain HTML forms, routed by net/http's ServeMux: no JavaScript and no build step. Contextual auto-escaping covers AC-009.4, and native form controls cover NFR-006. / Every change is a full page load. The contract describes form posts that return HTML rather than a JSON API, and HTML forms only send GET and POST, so delete is `POST /applications/{id}/delete`.
- A JSON API plus a hand-written JavaScript page: a clean JSON contract to show in the portfolio, and updates in place. / About twice the code (API handlers, JS rendering and escaping). Escaping in JS must be done by hand for AC-009.4, and there is more to check in 3 browsers.
- Both forms and a JSON API: either client can be used. / Two handler sets for the same FRs, and no FR asks for an API.
- A third-party router or template library: route groups and helpers. / A dependency that ServeMux's method and path patterns make unnecessary (constitution ladder step 2).

## Decision
Server-rendered pages with html/template, plain HTML forms and the standard library ServeMux. Each successful POST answers 303 See Other to the list page (post, redirect, get), so a reload never resends a change. The delete confirmation (AC-008.1) is its own page with a Confirm button and a Cancel link, so no JavaScript `confirm()` is needed. One hand-written stylesheet is compiled in with `embed` and served from `/static/style.css`. The deciding reason is the smallest build that meets AC-006.4, AC-009.4 and NFR-006 in a week.

## Consequences
- No JavaScript to write, test or secure. The CSP can forbid scripts entirely (`default-src 'none'`).
- Validation errors re-render the same page with status 422, so a reload after an error asks to resend the form. This is accepted: a 422 changed nothing.
- The stage change on the list page is a small form per row (a select and a Change button), not an instant change on select. Keyboard users press Tab and then Enter.
- The OpenAPI contract describes `application/x-www-form-urlencoded` requests and `text/html` responses.
- Adding a JSON API later means new handlers on top of the same CMP-tracker calls. Nothing in CMP-tracker or CMP-store changes.
