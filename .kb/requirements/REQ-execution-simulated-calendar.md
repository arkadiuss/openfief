---
title: The simulated venue trades Monday to Friday, and no other instrument has a calendar
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-248
  - decision:D-278
origin:
  kind: agent
  ref: Author decisions D-233, D-248, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:59.368Z'
semantic_text: The simulated broker's venue trades from Monday to Friday; a session lasts its whole day in the install's time zone; the demo's prices are of the venue's trading days; an instrument the simulated broker doesn't trade has no calendar; an instrument without a calendar has no quote.
rationale: How old a price is can't be told without the days its market traded, and a guessed calendar would make an old price look fresh.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f9af83d83d4ccbf53b1c44e041c6036a961d773edb5cfd66b5e66d7c562364c8
semantic_inventory:
  - claim_key: CLAIM-8EFC37B7A913F630
    claim_text: The simulated broker's venue trades from Monday to Friday
    role: descriptive
    status: missing
    span:
      start: 0
      end: 57
    subjects:
      - execution.simulated_calendar
  - claim_key: CLAIM-514C1149B91E70AC
    claim_text: a session lasts its whole day in the install's time zone
    role: descriptive
    status: missing
    span:
      start: 59
      end: 115
    subjects:
      - execution.simulated_calendar
  - claim_key: CLAIM-5A500FAD72F4711C
    claim_text: the demo's prices are of the venue's trading days
    role: descriptive
    status: missing
    span:
      start: 117
      end: 166
    subjects:
      - execution.simulated_calendar
  - claim_key: CLAIM-2734CD3DCE8CA478
    claim_text: an instrument the simulated broker doesn't trade has no calendar
    role: descriptive
    status: missing
    span:
      start: 168
      end: 232
    subjects:
      - execution.simulated_calendar
  - claim_key: CLAIM-4D8F648633DB3634
    claim_text: an instrument without a calendar has no quote
    role: descriptive
    status: missing
    span:
      start: 234
      end: 279
    subjects:
      - execution.simulated_calendar
logic_claims:
  - CLAIM-8EFC37B7A913F630
  - CLAIM-514C1149B91E70AC
  - CLAIM-5A500FAD72F4711C
  - CLAIM-2734CD3DCE8CA478
  - CLAIM-4D8F648633DB3634
id: REQ-execution-simulated-calendar
type: req
---
The simulated broker's venue trades from Monday to Friday; a session lasts its whole day in the install's time zone; the demo's prices are of the venue's trading days; an instrument the simulated broker doesn't trade has no calendar; an instrument without a calendar has no quote.

## Context

How old a price is can't be told without the days its market traded, and a guessed calendar would make an old price look fresh. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-248, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.