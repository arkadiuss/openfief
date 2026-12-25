---
title: A change of the budget ledger and its events are stored together or not at all, except a kill, which stands without its event
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-242
  - decision:D-247
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-24T19:49:10.216Z'
semantic_text: A change of the budget ledger and its events are stored together or not at all, except a kill, which stands without its event; an intent whose rules, market data or fees cannot be read, whose rules changed while it was judged, or whose market data is older than ten seconds by then is refused; a kill, a confirmed cancel and a fill need none of them; an intent refused that way leaves nothing but its attempt; the time of every change is the database's.
rationale: Every failure fails closed, and exits keep working (D-248), and a fill is always booked (D-247).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dfff2408d496e33da397fe8db2c93d76c21d9086352f26809fc79071244299da
semantic_inventory:
  - claim_key: CLAIM-637FB0054B087E60
    claim_text: A change of the budget ledger and its events are stored together or not at all, except a kill, which stands without its event
    role: exception
    status: missing
    span:
      start: 0
      end: 125
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-B833B4371FDBB924
    claim_text: an intent whose rules, market data or fees cannot be read, whose rules changed while it was judged, or whose market data is older than ten seconds by then is refused
    role: normative
    status: ontology_gap
    span:
      start: 127
      end: 292
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-678D3C17D2F2CA5A
    claim_text: a kill, a confirmed cancel and a fill need none of them
    role: descriptive
    status: missing
    span:
      start: 294
      end: 349
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-C381E489A5CCA7E8
    claim_text: an intent refused that way leaves nothing but its attempt
    role: descriptive
    status: missing
    span:
      start: 351
      end: 408
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-B3CE770C06679A1A
    claim_text: the time of every change is the database's
    role: descriptive
    status: missing
    span:
      start: 410
      end: 452
    subjects:
      - execution.ledger_fails_closed
logic_claims:
  - CLAIM-637FB0054B087E60
  - CLAIM-B833B4371FDBB924
  - CLAIM-678D3C17D2F2CA5A
  - CLAIM-C381E489A5CCA7E8
  - CLAIM-B3CE770C06679A1A
id: REQ-execution-ledger-fails-closed
type: req
---
A change of the budget ledger and its events are stored together or not at all, except a kill, which stands without its event; an intent whose rules, market data or fees cannot be read, whose rules changed while it was judged, or whose market data is older than ten seconds by then is refused; a kill, a confirmed cancel and a fill need none of them; an intent refused that way leaves nothing but its attempt; the time of every change is the database's.

## Context

Every failure fails closed, and exits keep working (D-248), and a fill is always booked (D-247). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.