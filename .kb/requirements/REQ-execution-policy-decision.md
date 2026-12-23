---
title: A fief's rules, with the owner's parameters, make one policy decision that names its rules and version, and fail closed
status: open
firmness: exploratory
semantic_text: A fief's policy is a set of rules, each with an ID and a version, evaluated with the parameters the owner set for it on the fief, the intent and the fief; the decision is a deny naming every rule that denied when any denies, else an allow naming every rule it passed; a rule that fails, decides anything but allow or deny, has no ID or version, or shares an ID, and a policy with no rules, fail the evaluation closed; a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny names at least one rule, no rule is named twice, and only an allow names the lease's reservation.
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:33.912Z'
semantic_inventory:
  - claim_key: CLAIM-2F6939D11D865137
    claim_text: A fief's policy is a set of rules, each with an ID and a version, evaluated with the parameters the owner set for it on the fief, the intent and the fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 153
    subjects:
      - execution.policy_decision
  - claim_key: CLAIM-308466D88D4E7CD6
    claim_text: the decision is a deny naming every rule that denied when any denies, else an allow naming every rule it passed
    role: normative
    status: ontology_gap
    span:
      start: 155
      end: 266
    subjects:
      - execution.policy_decision
  - claim_key: CLAIM-70D6C2183FA8413A
    claim_text: a rule that fails, decides anything but allow or deny, has no ID or version, or shares an ID, and a policy with no rules, fail the evaluation closed
    role: descriptive
    status: missing
    span:
      start: 268
      end: 416
    subjects:
      - execution.policy_decision
  - claim_key: CLAIM-05F43C53D4CDD104
    claim_text: a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny names at least one rule, no rule is named twice, and only an allow names the lease's reservation
    role: descriptive
    status: missing
    span:
      start: 418
      end: 608
    subjects:
      - execution.policy_decision
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5a049cf3c300f65fd5d61379cc0cc42636c210ed6e7168dc52b36d3b390b893d
logic_claims:
  - CLAIM-2F6939D11D865137
  - CLAIM-308466D88D4E7CD6
  - CLAIM-70D6C2183FA8413A
  - CLAIM-05F43C53D4CDD104
id: REQ-execution-policy-decision
type: req
rationale: Reason not stated beyond the decisions' own text
---
A fief's policy is a set of rules, each with an ID and a version, evaluated with the parameters the owner set for it on the fief, the intent and the fief; the decision is a deny naming every rule that denied when any denies, else an allow naming every rule it passed; a rule that fails, decides anything but allow or deny, has no ID or version, or shares an ID, and a policy with no rules, fail the evaluation closed; a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny names at least one rule, no rule is named twice, and only an allow names the lease's reservation.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists, limit orders only, price bands, rate limits, no leverage and minimum liquidity. The owner sets each fief's parameters and writes no rule. Each policy decision names the rules that matched and the rule set's version. A rule allows or denies; none asks for the owner's approval, which only the fief's mode does (D-235). Rules the owner writes come in a later milestone, and the rule interface leaves room for them.
>
> If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

D-242, D-248, docs/DESIGN.md and docs/proposals/control-plane.md.