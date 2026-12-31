---
title: The core holds each fief's scope, its instruments, sides, maximum notional per order and expiry, and checks every intent against it.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-240#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The core holds each fief's scope, its instruments, sides, maximum notional per order and expiry, and checks every intent against it.
origin:
  kind: import
  ref: design-decisions:D-240#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-D5D7B9132974573B
    claim_text: The core holds each fief's scope, its instruments, sides, maximum notional per order and expiry, and checks every intent against it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - execution.core_holds_each_fiefs_scope
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a000c6c668534b6dc6f8985403a9efabd763764c21f67f18907b6c72a1282f21
logic_claims:
  - CLAIM-D5D7B9132974573B
id: REQ-decision-d240-1-core-holds-each-fiefs-scope
type: req
---
The core holds each fief's scope, its instruments, sides, maximum notional per order and expiry, and checks every intent against it.

## Context

The gateway enforces GR-6 without the agent's help. A fief without a readable scope takes no intent. D-302 says which parts apply to a sale.

## Source

> The core holds each fief's scope (instruments, sides, a maximum notional per order, expiry), finds it from the agent's plugin identity (D-27) and checks every intent against it, so a kill or a revocation is one change that holds from the next call.

docs/DESIGN.md, D-240.