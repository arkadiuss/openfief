---
title: Minimum liquidity compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-273#1
origin:
  kind: import
  ref: design-decisions:D-273#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Minimum liquidity compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2e6a6d6a116043132ee056ce51e409fde6e5457c85f4f22c598711d2c1006055
semantic_inventory:
  - claim_key: CLAIM-0F97BAD30555C9E1
    claim_text: Minimum liquidity compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close
    role: descriptive
    status: missing
    span:
      start: 0
      end: 184
    subjects:
      - execution.liquidity_measure
logic_claims:
  - CLAIM-0F97BAD30555C9E1
id: REQ-decision-d273-1-liquidity-over-twenty-days
type: req
---
Minimum liquidity compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close.

## Context

Reason not stated beyond the decision's own text.

## Source

> Minimum liquidity (D-242) compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close. A threshold of zero switches the rule off. With a threshold set and fewer than 20 days of volume, the rule denies. For this, a market-data connector delivers each day's volume with its close.

docs/DESIGN.md, D-273.