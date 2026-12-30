---
title: 'Only a fill the broker reports can take a fief''s usage past its lease, and that suspends the fief, except where the order''s fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease; on an account without a trading connection, a fee the owner''s fee rule doesn''t explain doesn''t suspend the fief either.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-236#5
approved_by: author, 2026-12-27
approval_ref: 'the author''s answer in the session of 2026-12-27: yes, firm, to the exception in both D-247 and D-236, word for word'
semantic_text: 'Only a fill the broker reports can take a fief''s usage past its lease, and that suspends the fief, except where the order''s fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease; on an account without a trading connection, a fee the owner''s fee rule doesn''t explain doesn''t suspend the fief either.'
origin:
  kind: import
  ref: design-decisions:D-236#5
  approved_by: author, 2026-12-27
  recorded_at: '2026-12-30T11:42:45.000Z'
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
  - claim_key: CLAIM-80A456BBCDFD34B2
    claim_text: on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either
    role: descriptive
    status: missing
    span:
      start: 253
      end: 371
    subjects:
      - fiefs.fill_overspend
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b21b1c5751597bc669a3184e19c62e4df20c12fb100b2568c8fdb1a3268a4224
logic_claims:
  - CLAIM-F5C760942A38E275
  - CLAIM-80A456BBCDFD34B2
id: REQ-decision-d236-5-fill-past-the-lease-suspends-but-for-fees-alone
type: req
---
Only a fill the broker reports can take a fief's usage past its lease, and that suspends the fief, except where the order's fees alone did and the fee schedule explains them: then nothing is available for a buy until the usage is back within the lease; on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

On 2026-12-27 the author added the last sentence to D-236: OpenFief can't trade on such an account, so its fees are judged by a rule the owner typed in. A fee above it says more of that rule than of the broker, so it is booked and told, and suspends nothing (D-291).

## Source

> only a fill the broker reports can take it past, and that suspends the fief, except where the order's fees alone did and the fee schedule explains them (D-247): then nothing is available for a buy until the usage is back within the lease. On an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either (D-291).

docs/DESIGN.md, D-236.