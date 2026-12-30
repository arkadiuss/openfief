---
title: Ghostfolio is left alone while the record lists no account
status: open
firmness: default
tags:
  - views
origin:
  kind: agent
  ref: Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session
  recorded_at: '2026-12-29T23:31:49.350Z'
rationale: A view installed again has no grant and sees no account, and would otherwise empty everything it once wrote.
semantic_text: The Ghostfolio view must empty no Ghostfolio account while the record it reads lists no account at all.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 45d5cd0ba30464a2d1af1be97bd535495acee36271943b1101ab1ea713e5a69e
semantic_inventory:
  - claim_key: CLAIM-2229E2B071CCEEAC
    claim_text: The Ghostfolio view must empty no Ghostfolio account while the record it reads lists no account at all
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 102
    subjects:
      - views.ghostfolio_empty_record
logic_claims:
  - CLAIM-2229E2B071CCEEAC
id: REQ-views-ghostfolio-no-accounts-empties-nothing
type: req
---
The Ghostfolio view must empty no Ghostfolio account while the record it reads lists no account at all.

## Context

The price is that the last account's deletion is not cleaned up in Ghostfolio.

## Source

Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session.