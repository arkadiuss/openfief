---
title: A threshold of zero switches the minimum-liquidity rule off.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-273#2
origin:
  kind: import
  ref: design-decisions:D-273#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A threshold of zero switches the minimum-liquidity rule off.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 20b621efdb07be491545bd30a519ac4ff4fcba8563ae3257d58a82d35452b035
semantic_inventory:
  - claim_key: CLAIM-7B4AF4265D28020D
    claim_text: A threshold of zero switches the minimum-liquidity rule off
    role: descriptive
    status: missing
    span:
      start: 0
      end: 59
    subjects:
      - execution.liquidity_off
logic_claims:
  - CLAIM-7B4AF4265D28020D
id: REQ-decision-d273-2-liquidity-threshold-zero-is-off
type: req
---
A threshold of zero switches the minimum-liquidity rule off.

## Context

Reason not stated beyond the decision's own text.

## Source

> Minimum liquidity (D-242) compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close. A threshold of zero switches the rule off. With a threshold set and fewer than 20 days of volume, the rule denies. For this, a market-data connector delivers each day's volume with its close.

docs/DESIGN.md, D-273.