---
title: Kinds of approval that hang don't stop another
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, as long as the core has a connection for each kind, and the core must log an error when calls that hang leave a kind no room.
rationale: The third security review of approvals (2026-12-24) found that the hung enders of two kinds took up the whole bound, so a third kind's never ran. One call kept for each kind is the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:06:08.218Z'
semantic_inventory:
  - claim_key: CLAIM-07413DA9F59D8238
    claim_text: Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, as long as the core has a connection for each kind, and the core must log an error when calls that hang leave a kind no room
    role: normative
    status: missing
    span:
      start: 0
      end: 241
    subjects:
      - identity.approval_call_per_kind
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b651145757850c3a09534a85ffdc926e8eb7677788841bed3a295421626231eb
logic_claims:
  - CLAIM-07413DA9F59D8238
id: REQ-identity-approval-call-per-kind
type: req
---
Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, as long as the core has a connection for each kind, and the core must log an error when calls that hang leave a kind no room.

## Context

The third security review of approvals (2026-12-24) found that the hung enders of two kinds took up the whole bound, so a third kind's never ran. One call kept for each kind is the agent's design.

## Source

> two stuck kinds must not stop a third; log an error when hung calls fill the bound

Coordinator session's brief, 2026-12-24, after the third security review (N2).