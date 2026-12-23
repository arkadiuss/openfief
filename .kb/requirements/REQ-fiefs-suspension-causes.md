---
title: A breach suspends a fief for a lease breach or a reconciliation mismatch, the mismatch the headline, and the fief keeps every breach on its history
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-247
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:31:20.442Z'
semantic_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings or past_fee_schedule suspends it for a reconciliation mismatch; when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one; the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state; the breach kinds are a closed set whose cause is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 33608a503e850eb43cac2fbc827dbd35d7659b03003a9cf08e8a01056cfa16a9
semantic_inventory:
  - claim_key: CLAIM-2030B25B3387A850
    claim_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings or past_fee_schedule suspends it for a reconciliation mismatch
    role: descriptive
    status: missing
    span:
      start: 0
      end: 217
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-A77312E40B07743E
    claim_text: when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one
    role: condition
    status: ontology_gap
    span:
      start: 219
      end: 407
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-7818A204E222C64C
    claim_text: the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state
    role: descriptive
    status: missing
    span:
      start: 409
      end: 523
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-0714034CF2793A25
    claim_text: the breach kinds are a closed set whose cause is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown
    role: normative
    status: ontology_gap
    span:
      start: 525
      end: 708
    subjects:
      - fiefs.suspension_cause
logic_claims:
  - CLAIM-2030B25B3387A850
  - CLAIM-A77312E40B07743E
  - CLAIM-7818A204E222C64C
  - CLAIM-0714034CF2793A25
rationale: Reason not stated
id: REQ-fiefs-suspension-causes
type: req
---
A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order, past_holdings or past_fee_schedule suspends it for a reconciliation mismatch; when breaches of both kinds are raised, the reconciliation mismatch is the headline, and a fief suspended for a lease breach takes the mismatch as its cause when a later booking raises one; the fief appends every breach, with its kind, its cause and the fill that raised it, to its history in every state; the breach kinds are a closed set whose cause is given by an exhaustive switch, and only a breach kind read from stored data falls back to a reconciliation mismatch when it is unknown.

## Context

Reason not stated

## Source

> Keep every breach. reconciliation_mismatch stays the headline when both kinds occur, but the fief records every breach on its history as a list of records (kind, cause, fill ID). A later breach on an already suspended fief is appended too.
>
> Make breach kinds a closed enum with an exhaustive switch, so a kind added without a cause fails the build or lint. Keep the fallback to reconciliation_mismatch only in a function that parses stored data.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.
