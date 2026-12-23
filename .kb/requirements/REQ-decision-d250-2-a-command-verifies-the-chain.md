---
title: A command verifies the chain.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-250#2
origin:
  kind: import
  ref: design-decisions:D-250#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T18:30:09.296Z'
approved_by: author, 2026-12-23
semantic_text: A command verifies the chain.
semantic_inventory:
  - claim_key: CLAIM-4FB6F419A8DFCE12
    claim_text: A command verifies the chain
    role: descriptive
    status: missing
    span:
      start: 0
      end: 28
    subjects:
      - audit.chain_verification
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 17e173d178c1232b1283690c33a0def039cba7986281cdee02a21f4744a308c0
logic_claims:
  - CLAIM-4FB6F419A8DFCE12
id: REQ-decision-d250-2-a-command-verifies-the-chain
type: req
---
A command verifies the chain.

## Context

Reason not stated beyond the decision's own text.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.

docs/DESIGN.md, D-250.