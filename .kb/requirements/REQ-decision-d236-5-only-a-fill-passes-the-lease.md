---
title: Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-236#5
origin:
  kind: import
  ref: design-decisions:D-236#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7ac521c944f87cd7f2f9d417de86916c7cdcb71ed78c444b02e2a311172a775e
semantic_inventory:
  - claim_key: CLAIM-6F661CF4279A8EC2
    claim_text: Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief
    role: normative
    status: missing
    span:
      start: 0
      end: 97
    subjects:
      - fiefs.usage_past_lease
logic_claims:
  - CLAIM-6F661CF4279A8EC2
id: REQ-decision-d236-5-only-a-fill-passes-the-lease
type: req
---
Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief.

## Context

Reason not stated beyond the decision's own text.

## Source

> A lease is one amount in one currency, and its fief trades only instruments quoted in that currency. The fief's usage is what its reservations hold, plus the cost of its holdings' lots, plus its losses and fees not won back. The gateway refuses any request of the fief's that would take its usage past the lease; only a fill the broker reports can take it past, and that suspends the fief (D-247). Market value never counts: a rise in price uses no lease and gives no buying power.

docs/DESIGN.md, D-236.