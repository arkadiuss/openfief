---
title: A kill or a revocation is one change that holds from the agent's next call.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-240#3
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A kill or a revocation is one change that holds from the agent's next call.
origin:
  kind: import
  ref: design-decisions:D-240#3
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-B321A4C9DA3B7AD2
    claim_text: A kill or a revocation is one change that holds from the agent's next call
    role: descriptive
    status: missing
    span:
      start: 0
      end: 74
    subjects:
      - execution.kill_or_revocation_holds_from_the_next_call
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d54218a365a54bbd636b7aadb7d6b5c43b5b423f67071c70c89b7f591a3ce74e
logic_claims:
  - CLAIM-B321A4C9DA3B7AD2
id: REQ-decision-d240-3-kill-or-revocation-holds-from-the-next-call
type: req
---
A kill or a revocation is one change that holds from the agent's next call.

## Context

Nothing the agent holds has to be called back, since authority is read on every call.

## Source

> The core holds each fief's scope (instruments, sides, a maximum notional per order, expiry), finds it from the agent's plugin identity (D-27) and checks every intent against it, so a kill or a revocation is one change that holds from the next call.

docs/DESIGN.md, D-240.