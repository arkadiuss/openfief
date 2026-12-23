---
title: Following proposal P-26, pending the author's decision, a policy decision carries its policy version and names the rule behind every deny
status: open
firmness: default
semantic_text: Following proposal P-26, pending the author's decision, a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:13.458Z'
semantic_inventory:
  - claim_key: CLAIM-CBA631B2A3AB4ED1
    claim_text: Following proposal P-26, pending the author's decision, a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation
    role: descriptive
    status: missing
    span:
      start: 0
      end: 282
    subjects:
      - execution.policy_decision
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8d6ab1e2985a79bc2ca074fa8a3c4d70a4f1ac295cf484f14ed73e64ae0b211a
logic_claims:
  - CLAIM-CBA631B2A3AB4ED1
id: REQ-execution-policy-decision
type: req
---
Following proposal P-26, pending the author's decision, a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A PolicyDecision value type carrying rule IDs and a policy version (no rules engine yet; P-11d is undecided).

Coordinator brief, 2026-12-22.