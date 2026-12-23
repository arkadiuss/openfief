---
title: A policy decision carries its policy version and names the rule behind every deny
status: open
firmness: exploratory
semantic_text: A policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.
tags:
  - control-plane
  - proposal:P-26
origin:
  kind: agent
  ref: Proposal P-26 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:42.521Z'
semantic_inventory:
  - claim_key: CLAIM-CB8C629BC336A5C0
    claim_text: A policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation
    role: descriptive
    status: missing
    span:
      start: 0
      end: 226
    subjects:
      - execution.policy_decision
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4450020dbaeba8b8bc430ed9b450b826def10d23d095d2610b41e09b90d80535
logic_claims:
  - CLAIM-CB8C629BC336A5C0
id: REQ-execution-policy-decision
type: req
---
A policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.

## Context

The behaviour follows proposal P-26 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> The PolicyDecision value of P-26 with its rule IDs and policy version.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.