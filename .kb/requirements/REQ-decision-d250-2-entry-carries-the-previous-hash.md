---
title: Each audit entry carries the hash of the entry before it.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-250#2
origin:
  kind: import
  ref: design-decisions:D-250#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T18:29:20.104Z'
approved_by: author, 2026-12-23
semantic_text: Each audit entry carries the hash of the entry before it.
semantic_inventory:
  - claim_key: CLAIM-4B171C21A2D3E36B
    claim_text: Each audit entry carries the hash of the entry before it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 56
    subjects:
      - audit.entry_previous_hash
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 370684594d4dbe4c2f6906d319df2cf0131487d7de23af785855a1d7aee14039
logic_claims:
  - CLAIM-4B171C21A2D3E36B
id: REQ-decision-d250-2-entry-carries-the-previous-hash
type: req
---
Each audit entry carries the hash of the entry before it.

## Context

Reason not stated beyond the decision's own text.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.

docs/DESIGN.md, D-250.