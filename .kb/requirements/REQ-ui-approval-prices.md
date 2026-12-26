---
title: An approval's page says which of its instruments have a price
status: open
firmness: exploratory
tags:
  - ui
  - approvals
semantic_text: While a request for an approval that names instruments is open, its page must say for each one, by ISIN and symbol, the last day OpenFief has a close and a volume of at the source it is valued at, and must warn of one that lacks either without withholding the approval.
rationale: An agent's order in an instrument without a price or a turnover may be refused, so the owner should know it before they sign (D-244). It is shown and not signed, since it changes every day. That it looks back 60 days is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25
  recorded_at: '2026-12-25T09:04:49.615Z'
semantic_inventory:
  - claim_key: CLAIM-210BA9153CD2AC9D
    claim_text: While a request for an approval that names instruments is open, its page must say for each one, by ISIN and symbol, the last day OpenFief has a close and a volume of at the source it is valued at, and must warn of one that lacks either without withholding the approval
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 268
    subjects:
      - ui.approval_prices
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 486803c4d36e2d707792ff94ab9b00da92cdbff0979762a77dd727a4ce9dfee8
logic_claims:
  - CLAIM-210BA9153CD2AC9D
id: REQ-ui-approval-prices
type: req
---
While a request for an approval that names instruments is open, its page must say for each one, by ISIN and symbol, the last day OpenFief has a close and a volume of at the source it is valued at, and must warn of one that lacks either without withholding the approval.

## Context

An agent's order in an instrument without a price or a turnover may be refused, so the owner should know it before they sign (D-244). It is shown and not signed, since it changes every day. That it looks back 60 days is the agent's choice.

## Source

> say for each one whether a close and a volume exist for it now, with their day
>
> No price is a warning, no reason to refuse. It is shown, not signed, so it needs no place in the text. Whole instruments, ISIN and symbol.

Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25; D-244, D-273.