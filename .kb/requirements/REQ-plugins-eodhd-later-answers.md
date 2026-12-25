---
title: A failing answer for a fief's instrument costs only its own price
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: When EODHD's answer for an instrument or index the owner neither holds nor targets fails or takes too long, the eodhd plugin must count it among the missing prices and deliver the rest; a sync in which EODHD answered nothing must fail.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:34.157Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 73f03862444906973384d504e86ecc7255e8cd143cde9d527ebf555d9af7664c
semantic_inventory:
  - claim_key: CLAIM-E5F9F0D23D14CD47
    claim_text: When EODHD's answer for an instrument or index the owner neither holds nor targets fails or takes too long, the eodhd plugin must count it among the missing prices and deliver the rest
    role: condition
    status: missing
    span:
      start: 0
      end: 184
    subjects:
      - plugins.eodhd_later_answers
  - claim_key: CLAIM-EB841BB49886F060
    claim_text: a sync in which EODHD answered nothing must fail
    role: normative
    status: missing
    span:
      start: 186
      end: 234
    subjects:
      - plugins.eodhd_later_answers
logic_claims:
  - CLAIM-E5F9F0D23D14CD47
  - CLAIM-EB841BB49886F060
id: REQ-plugins-eodhd-later-answers
type: req
---
When EODHD's answer for an instrument or index the owner neither holds nor targets fails or takes too long, the eodhd plugin must count it among the missing prices and deliver the rest; a sync in which EODHD answered nothing must fail.

## Context

A failure for a holding or a target still fails the sync, so the core tries again. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25