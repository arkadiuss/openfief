---
title: With a minimum-liquidity threshold set and fewer than 20 days of volume, the rule denies.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-273#3
origin:
  kind: import
  ref: design-decisions:D-273#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: With a minimum-liquidity threshold set and fewer than 20 days of volume, the rule denies.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4a91b6ffe22969b05d97c926fc3213af3d82a6d3d00397c3b7e7bec7f332f971
semantic_inventory:
  - claim_key: CLAIM-82D2FCE6C0DE6A99
    claim_text: With a minimum-liquidity threshold set and fewer than 20 days of volume, the rule denies
    role: descriptive
    status: missing
    span:
      start: 0
      end: 88
    subjects:
      - execution.liquidity_missing_days
logic_claims:
  - CLAIM-82D2FCE6C0DE6A99
id: REQ-decision-d273-3-liquidity-too-few-days-denies
type: req
---
With a minimum-liquidity threshold set and fewer than 20 days of volume, the rule denies.

## Context

Reason not stated beyond the decision's own text.

## Source

> Minimum liquidity (D-242) compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close. A threshold of zero switches the rule off. With a threshold set and fewer than 20 days of volume, the rule denies. For this, a market-data connector delivers each day's volume with its close.

docs/DESIGN.md, D-273.