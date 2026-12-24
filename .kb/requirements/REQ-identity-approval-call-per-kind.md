---
title: Kinds of approval that hang don't stop another
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, the core must refuse to start when its pool has too few connections for that, and it must log an error when calls that hang leave a kind no room.
rationale: The third security review of approvals (2026-12-24) found that the hung enders of two kinds took up the whole bound, so a third kind's never ran, and afterwards that three kinds did the same to a fourth on a pool of four connections. One call kept for each kind, and one connection more for it, are the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T08:10:52.178Z'
semantic_inventory:
  - claim_key: CLAIM-F02637DFC534710F
    claim_text: Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, the core must refuse to start when its pool has too few connections for that, and it must log an error when calls that hang leave a kind no room
    role: normative
    status: missing
    span:
      start: 0
      end: 261
    subjects:
      - identity.approval_call_per_kind
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 75ac8f02a41e79d68c6ef6dc0e0b0982b22548217b0cf1d340f5fc3248badad6
logic_claims:
  - CLAIM-F02637DFC534710F
id: REQ-identity-approval-call-per-kind
type: req
---
Calls to the takers and enders of some kinds of approval that hang must not keep those of another kind from running, the core must refuse to start when its pool has too few connections for that, and it must log an error when calls that hang leave a kind no room.

## Context

The third security review of approvals (2026-12-24) found that the hung enders of two kinds took up the whole bound, so a third kind's never ran, and afterwards that three kinds did the same to a fourth on a pool of four connections. One call kept for each kind, and one connection more for it, are the agent's design.

## Source

> two stuck kinds must not stop a third; log an error when hung calls fill the bound
>
> Give every configured kind a call of its own, preferably by sizing the pool from the number of kinds, otherwise by refusing to start.

Coordinator session's briefs, 2026-12-24, after the third security review (N2) and of the follow-ups.