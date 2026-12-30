---
title: 'Only a fill the broker reports can take a fief''s usage past its lease, and that suspends the fief, except where the order''s fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease.'
status: closed
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-236#5
origin:
  kind: import
  ref: design-decisions:D-236#5
  approved_by: author, 2026-12-26
  recorded_at: '2026-12-26T15:01:40.000Z'
approved_by: author, 2026-12-26
semantic_text: 'Only a fill the broker reports can take a fief''s usage past its lease, and that suspends the fief, except where the order''s fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease.'
semantic_inventory:
  - claim_key: CLAIM-F5C760942A38E275
    claim_text: 'Only a fill the broker reports can take a fief''s usage past its lease, and that suspends the fief, except where the order''s fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease'
    role: exception
    status: missing
    span:
      start: 0
      end: 251
    subjects:
      - fiefs.fill_overspend
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b10632cc4302fc6a49b82598861e95487e848350c8705c144dae8657eafc6e65
logic_claims:
  - CLAIM-F5C760942A38E275
approval_ref: 'the author''s answer in the session of 2026-12-26: keep such a fief running, able to sell and not to buy, with a note in the Inbox'
id: REQ-decision-d236-5-fill-past-the-lease-suspends-but-for-explained-fees
type: req
---
Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief, except where the order's fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

On 2026-12-26 the author added the exception to D-236, for a fief on a used lease whose order was filled in parts with a minimum fee on each: it keeps running, can't buy while it is past its lease, and can still sell.

## Source

> only a fill the broker reports can take it past, and that suspends the fief, except where the order's fees alone did and the fee schedule explains them (D-247): then nothing is available for a buy until the usage is back within the lease.

docs/DESIGN.md, D-236.