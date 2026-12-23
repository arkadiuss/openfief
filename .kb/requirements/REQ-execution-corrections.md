---
title: A later confirmation from the broker corrects the filled quantity of a cancelled order, within what is booked and the order's quantity
status: open
semantic_text: A later confirmation from the broker for a cancelled order replaces the filled quantity confirmed before it, when it is no less than what is booked and no more than the order, and is recorded with both quantities, its time and the broker's reference; only the newest confirmation counts, and one delivered again changes nothing; a lower quantity releases each unit once, and a higher one releases nothing and marks the order for the reconciler; an order committed, reconciled or settled by the owner keeps its state and the correction releases nothing.
tags:
  - control-plane
  - proposal:P-82
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:44.917Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d874e093e466a7d959d22f620a9af6f5949e18b302a49508c10750db98777bfb
semantic_inventory:
  - claim_key: CLAIM-73CBE6DE1B0B4868
    claim_text: A later confirmation from the broker for a cancelled order replaces the filled quantity confirmed before it, when it is no less than what is booked and no more than the order, and is recorded with both quantities, its time and the broker's reference
    role: normative
    status: missing
    span:
      start: 0
      end: 249
    subjects:
      - execution.broker_correction
  - claim_key: CLAIM-294F626B4CFDAC71
    claim_text: only the newest confirmation counts, and one delivered again changes nothing
    role: descriptive
    status: missing
    span:
      start: 251
      end: 327
    subjects:
      - execution.broker_correction
  - claim_key: CLAIM-0BBA2A2A7AB2741A
    claim_text: a lower quantity releases each unit once, and a higher one releases nothing and marks the order for the reconciler
    role: descriptive
    status: missing
    span:
      start: 329
      end: 443
    subjects:
      - execution.broker_correction
  - claim_key: CLAIM-6A56B9C86F38F749
    claim_text: an order committed, reconciled or settled by the owner keeps its state and the correction releases nothing
    role: descriptive
    status: missing
    span:
      start: 445
      end: 551
    subjects:
      - execution.broker_correction
logic_claims:
  - CLAIM-73CBE6DE1B0B4868
  - CLAIM-294F626B4CFDAC71
  - CLAIM-0BBA2A2A7AB2741A
  - CLAIM-6A56B9C86F38F749
id: REQ-execution-corrections
type: req
---
A later confirmation from the broker for a cancelled order replaces the filled quantity confirmed before it, when it is no less than what is booked and no more than the order, and is recorded with both quantities, its time and the broker's reference; only the newest confirmation counts, and one delivered again changes nothing; a lower quantity releases each unit once, and a higher one releases nothing and marks the order for the reconciler; an order committed, reconciled or settled by the owner keeps its state and the correction releases nothing.

## Context

Reason not stated beyond the texts quoted below.

## Source

> An order the broker over-reports. A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit and its reservation open (D-249). A later confirmation from the broker for the same order corrects an earlier one: down to no less than what has been booked, up to no more than the order. Each correction is kept as its own record and audited. An older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If none comes, nothing is released on a timer. Reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest and is the owner's audited action. Settling is the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked, as any fill is.

P-82, docs/DESIGN.md and docs/proposals/control-plane.md.