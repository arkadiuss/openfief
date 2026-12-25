---
title: A link from another site opens its page without a new sign-in
status: open
firmness: exploratory
tags:
  - ui
semantic_text: When another site's link leads to a listed page and the browser sends no session cookie, the built-in UI must open that page once more from itself before it shows the ways to sign in, and must keep the session cookie SameSite=Strict.
rationale: SameSite=Strict holds the cookie back on every navigation from a mail or chat, so a signed-in person would be asked to sign in again. A request from the UI's own page carries it. What another site gains is that a listed page is opened, and a listed page changes nothing on a GET.
origin:
  kind: agent
  ref: The coordinator session's brief for the return after login, 2026-12-24
  recorded_at: '2026-12-24T16:02:10.214Z'
semantic_inventory:
  - claim_key: CLAIM-6DA701FD015482B8
    claim_text: When another site's link leads to a listed page
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 47
    subjects:
      - ui.link_from_another_site
  - claim_key: CLAIM-CA385CCEFD09E7A7
    claim_text: the browser sends no session cookie, the built-in UI must open that page once more from itself before it shows the ways to sign in, and must keep the session cookie SameSite=Strict
    role: normative
    status: ontology_gap
    span:
      start: 52
      end: 232
    subjects:
      - ui.link_from_another_site
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 243031a007e65672d4f41e8feb9ddd6411807fa2787141113096fb1aa3685248
logic_claims:
  - CLAIM-6DA701FD015482B8
  - CLAIM-CA385CCEFD09E7A7
id: REQ-ui-link-from-another-site
type: req
---
When another site's link leads to a listed page and the browser sends no session cookie, the built-in UI must open that page once more from itself before it shows the ways to sign in, and must keep the session cookie SameSite=Strict.

## Context

SameSite=Strict holds the cookie back on every navigation from a mail or chat, so a signed-in person would be asked to sign in again. A request from the UI's own page carries it. What another site gains is that a listed page is opened, and a listed page changes nothing on a GET.

## Source

The coordinator session's brief, 2026-12-24: after login the page that was asked for opens, only a path on this site, nothing that acts on a GET, never into an error loop, without weakening the cookie.