---
title: The owner sees what a kill would stop, kills it with a signature and is told what came of it
status: open
firmness: exploratory
tags:
  - views
  - decision:D-245
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:41.075Z'
semantic_text: Only an owner session is served; the owner sees the fiefs, the open orders and the owner's own sales that a kill of one agent, one sleeve or everything would find before they sign it; a scope of no known kind is refused; a kill that can't be recorded cancels its orders at the broker all the same and is told as one that doesn't stand; a kill goes on when its caller hangs up; clearing a kill is refused where no approval for it is served.
rationale: The owner decides on a kill by what it reaches, and a kill that seems to stand but doesn't would leave agents trading. A later kind of scope that an older core took for everything would stop too much.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f3a338690046377a9c735a39c47c099de591e8f53ba98c38dded05dd642bc186
semantic_inventory:
  - claim_key: CLAIM-5851F20FDC84E9F2
    claim_text: Only an owner session is served
    role: descriptive
    status: missing
    span:
      start: 0
      end: 31
    subjects:
      - views.owner_kills
  - claim_key: CLAIM-0FFD1F29E98FCE6D
    claim_text: the owner sees the fiefs, the open orders and the owner's own sales that a kill of one agent, one sleeve or everything would find before they sign it
    role: normative
    status: ontology_gap
    span:
      start: 33
      end: 182
    subjects:
      - views.owner_kills
  - claim_key: CLAIM-ABB8345D0D4001A6
    claim_text: a scope of no known kind is refused
    role: descriptive
    status: missing
    span:
      start: 184
      end: 219
    subjects:
      - views.owner_kills
  - claim_key: CLAIM-9D14896A43AFEDAC
    claim_text: a kill that can't be recorded cancels its orders at the broker all the same and is told as one that doesn't stand
    role: normative
    status: missing
    span:
      start: 221
      end: 334
    subjects:
      - views.owner_kills
  - claim_key: CLAIM-79B1D05F694CDD45
    claim_text: a kill goes on when its caller hangs up
    role: normative
    status: ontology_gap
    span:
      start: 336
      end: 375
    subjects:
      - views.owner_kills
  - claim_key: CLAIM-7AAA61595891F985
    claim_text: clearing a kill is refused where no approval for it is served
    role: descriptive
    status: missing
    span:
      start: 377
      end: 438
    subjects:
      - views.owner_kills
logic_claims:
  - CLAIM-5851F20FDC84E9F2
  - CLAIM-0FFD1F29E98FCE6D
  - CLAIM-ABB8345D0D4001A6
  - CLAIM-9D14896A43AFEDAC
  - CLAIM-79B1D05F694CDD45
  - CLAIM-7AAA61595891F985
id: REQ-views-owner-kills
type: req
---
Only an owner session is served; the owner sees the fiefs, the open orders and the owner's own sales that a kill of one agent, one sleeve or everything would find before they sign it; a scope of no known kind is refused; a kill that can't be recorded cancels its orders at the broker all the same and is told as one that doesn't stand; a kill goes on when its caller hangs up; clearing a kill is refused where no approval for it is served.

## Context

The owner decides on a kill by what it reaches, and a kill that seems to stand but doesn't would leave agents trading. A later kind of scope that an older core took for everything would stop too much. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26.