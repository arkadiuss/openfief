---
title: A core that serves with trading on runs the order gateway until it stops, and then waits for its calls
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
  - decision:D-211
semantic_text: A core that serves with trading on runs the order gateway in the background; when it stops it waits, within its shutdown timeout, until the gateway has stored what its calls came to; a failure that goes on is logged by its kind when it starts and then every five minutes, never with its text.
rationale: 'An answer of the broker that isn''t stored leaves an order nobody can account for, and an error''s text may name an instrument or an amount. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-36, D-211, D-245 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on running the order gateway, 2026-12-26
  recorded_at: '2026-12-26T02:49:16.000Z'
semantic_inventory:
  - claim_key: CLAIM-9BB5F78A79C3F599
    claim_text: A core that serves with trading on runs the order gateway in the background
    role: descriptive
    status: missing
    span:
      start: 0
      end: 75
    subjects:
      - core.trading_loops
  - claim_key: CLAIM-C029EF511080474D
    claim_text: when it stops it waits, within its shutdown timeout, until the gateway has stored what its calls came to
    role: condition
    status: ontology_gap
    span:
      start: 77
      end: 181
    subjects:
      - core.trading_loops
  - claim_key: CLAIM-22AB1BB24C5935C0
    claim_text: a failure that goes on is logged by its kind when it starts and then every five minutes, never with its text
    role: normative
    status: ontology_gap
    span:
      start: 183
      end: 291
    subjects:
      - core.trading_loops
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 51b3cb7f7617096a5206589eb382accae8e27c76fc060da303e44dff9e7ae00f
logic_claims:
  - CLAIM-9BB5F78A79C3F599
  - CLAIM-C029EF511080474D
  - CLAIM-22AB1BB24C5935C0
id: REQ-core-trading-loops
type: req
---
A core that serves with trading on runs the order gateway in the background; when it stops it waits, within its shutdown timeout, until the gateway has stored what its calls came to; a failure that goes on is logged by its kind when it starts and then every five minutes, never with its text.

## Context

An answer of the broker that isn't stored leaves an order nobody can account for, and an error's text may name an instrument or an amount. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-36, D-211, D-245 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on running the order gateway, 2026-12-26.