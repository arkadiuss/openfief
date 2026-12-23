---
title: Every confirmation of an order's cancel that is taken is kept, in its order, and what it frees is released from the fief in the same transaction, each unit once
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
  - P-82
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T18:37:35.570Z'
semantic_text: Every confirmation of an order's cancel that is taken is kept, in its order, and what it frees is released from the fief in the same transaction, each unit once; an order the owner settles at what is booked ends and frees the rest of its reservation in one transaction, once, with an event that names their session.
rationale: A broker may confirm more than it ever reports (P-82, proposed), and only what it confirms unfilled is released (D-249), so releasing a unit twice would lend it twice.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ee5c3234b33725cf80c6dd572dcd2c3b7c720750167db1d0d306ad32d3e46fea
semantic_inventory:
  - claim_key: CLAIM-FC77269030EBBACE
    claim_text: Every confirmation of an order's cancel that is taken is kept, in its order, and what it frees is released from the fief in the same transaction, each unit once
    role: descriptive
    status: missing
    span:
      start: 0
      end: 160
    subjects:
      - execution.stored_corrections
  - claim_key: CLAIM-684460E241076EF9
    claim_text: an order the owner settles at what is booked ends and frees the rest of its reservation in one transaction, once, with an event that names their session
    role: descriptive
    status: missing
    span:
      start: 162
      end: 314
    subjects:
      - execution.stored_corrections
logic_claims:
  - CLAIM-FC77269030EBBACE
  - CLAIM-684460E241076EF9
id: REQ-execution-corrections-stored
type: req
---
Every confirmation of an order's cancel that is taken is kept, in its order, and what it frees is released from the fief in the same transaction, each unit once; an order the owner settles at what is booked ends and frees the rest of its reservation in one transaction, once, with an event that names their session.

## Context

A broker may confirm more than it ever reports (P-82, proposed), and only what it confirms unfilled is released (D-249), so releasing a unit twice would lend it twice. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.