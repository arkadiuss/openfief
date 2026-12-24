---
title: No kind of approval is configured before a context asks for one
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must serve no kind of approval until a context that asks for that kind is part of it.
rationale: Adding a passkey now takes a signature by one the owner has (D-183), so the built-in UI can no longer approve alone, which this waited for before. What is missing is the contexts that ask and the pages that show the requests.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:35.037Z'
semantic_inventory:
  - claim_key: CLAIM-4A23A2CD843C1BD7
    claim_text: The core must serve no kind of approval until a context that asks for that kind is part of it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 93
    subjects:
      - approval.kinds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5071c2535a67ccf0ac83f5bf2dc507b01a5e1e1c00a222a25587b1a3c4e2b5db
logic_claims:
  - CLAIM-4A23A2CD843C1BD7
id: REQ-core-approval-kinds-unconfigured
type: req
---
The core must serve no kind of approval until a context that asks for that kind is part of it.

## Context

Adding a passkey now takes a signature by one the owner has (D-183), so the built-in UI can no longer approve alone, which this waited for before. What is missing is the contexts that ask and the pages that show the requests.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.