---
title: A breach suspends a fief for a lease breach or a reconciliation mismatch, the mismatch the headline, but for fees the schedule explains, and the fief keeps every breach on its history
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-247
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:15.873Z'
semantic_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings, past_fee_schedule or fee_not_checked suspends it for a reconciliation mismatch, as does settling an order that raises past_fee_schedule; fee_past_reservation and past_fee_rule suspend nothing; past_lease is raised by a fill that takes the usage past the lease, or further past it, by more than its fee_past_reservation and past_fee_rule cover; when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one; the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state; the breach kinds are a closed set whose cause, or none, is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6b9dbd1d56e8ee87ee00169e093174e0546bb2e4098f1047754720b74b15e02e
semantic_inventory:
  - claim_key: CLAIM-139DEF27844F2441
    claim_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings, past_fee_schedule or fee_not_checked suspends it for a reconciliation mismatch, as does settling an order that raises past_fee_schedule
    role: descriptive
    status: missing
    span:
      start: 0
      end: 291
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-0FEBAD4CD45BB461
    claim_text: fee_past_reservation and past_fee_rule suspend nothing
    role: descriptive
    status: missing
    span:
      start: 293
      end: 347
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-014D62E8B547DF8D
    claim_text: past_lease is raised by a fill that takes the usage past the lease, or further past it, by more than its fee_past_reservation and past_fee_rule cover
    role: descriptive
    status: missing
    span:
      start: 349
      end: 498
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-A77312E40B07743E
    claim_text: when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one
    role: condition
    status: ontology_gap
    span:
      start: 500
      end: 688
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-7818A204E222C64C
    claim_text: the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state
    role: descriptive
    status: missing
    span:
      start: 690
      end: 804
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-F73C8708D554AE12
    claim_text: the breach kinds are a closed set whose cause, or none, is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown
    role: normative
    status: ontology_gap
    span:
      start: 806
      end: 999
    subjects:
      - fiefs.suspension_cause
logic_claims:
  - CLAIM-139DEF27844F2441
  - CLAIM-0FEBAD4CD45BB461
  - CLAIM-014D62E8B547DF8D
  - CLAIM-A77312E40B07743E
  - CLAIM-7818A204E222C64C
  - CLAIM-F73C8708D554AE12
rationale: 'The owner clears a lease breach with a top-up, and can''t clear a disagreement with the broker so, so the mismatch must be the headline. Fees the schedule explains are neither: suspending the fief for them would cost the owner a signature for nothing they can correct. The part of an order that comes after them took nothing past the lease, so it isn''t told of.'
id: REQ-fiefs-suspension-causes
type: req
---
A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings, past_fee_schedule or fee_not_checked suspends it for a reconciliation mismatch, as does settling an order that raises past_fee_schedule; fee_past_reservation and past_fee_rule suspend nothing; past_lease is raised by a fill that takes the usage past the lease, or further past it, by more than its fee_past_reservation and past_fee_rule cover; when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one; the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state; the breach kinds are a closed set whose cause, or none, is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown.

## Context

The owner clears a lease breach with a top-up, and can't clear a disagreement with the broker so, so the mismatch must be the headline. Fees the schedule explains are neither: suspending the fief for them would cost the owner a signature for nothing they can correct. The part of an order that comes after them took nothing past the lease, so it isn't told of.

## Source

> Keep every breach. reconciliation_mismatch stays the headline when both kinds occur, but the fief records every breach on its history as a list of records (kind, cause, fill ID). A later breach on an already suspended fief is appended too.
>
> Make breach kinds a closed enum with an exhaustive switch, so a kind added without a cause fails the build or lint. Keep the fallback to reconciliation_mismatch only in a function that parses stored data.
>
> A fill that passes its reservation by its fee alone, as when a broker charges its minimum fee on each part of an order, doesn't suspend the fief where the fee schedule explains the fee of each part: it is booked, and an attention item (D-130) tells the owner.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them; D-247, docs/DESIGN.md; the coordinator session's rulings on the plan for it, 2026-12-26. And D-291 with the sentences of 2026-12-27 in D-247 and D-236.