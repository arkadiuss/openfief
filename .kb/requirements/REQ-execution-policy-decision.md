---
title: A fief's rules, with the owner's parameters, make one policy decision that names its rules and version, and fail closed
status: open
firmness: exploratory
semantic_text: A fief's policy is a set of rules, each with an ID and a version, evaluated with the parameters the owner set for it on the fief, the intent and the fief; the decision is a deny naming every rule that denied when any denies, else a needs-approval naming every rule that needs the owner, else an allow naming every rule it passed; a rule that fails, decides outside the three outcomes, has no ID or version, or shares an ID fails the evaluation closed; a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:31.166Z'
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
  - claim_key: CLAIM-6C6C0EA9C0EC46B6
    claim_text: the decision is a deny naming every rule that denied when any denies, else a needs-approval naming every rule that needs the owner, else an allow naming every rule it passed
    role: normative
    status: ontology_gap
    span:
      start: 155
      end: 328
    subjects:
      - execution.policy_decision
  - claim_key: CLAIM-41AF34F1AFC8B348
    claim_text: a rule that fails, decides outside the three outcomes, has no ID or version, or shares an ID fails the evaluation closed
    role: descriptive
    status: missing
    span:
      start: 330
      end: 450
    subjects:
      - execution.policy_decision
  - claim_key: CLAIM-CB8C629BC336A5C0
    claim_text: a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation
    role: descriptive
    status: missing
    span:
      start: 452
      end: 678
    subjects:
      - execution.policy_decision
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 653d6a52530e99b5199ba35b878b1376c11b4f38bfaf0c47121c9d3eebb9b66c
logic_claims:
  - CLAIM-2F6939D11D865137
  - CLAIM-6C6C0EA9C0EC46B6
  - CLAIM-41AF34F1AFC8B348
  - CLAIM-CB8C629BC336A5C0
id: REQ-execution-policy-decision
type: req
rationale: Reason not stated beyond the decisions' own text
---
A fief's policy is a set of rules, each with an ID and a version, evaluated with the parameters the owner set for it on the fief, the intent and the fief; the decision is a deny naming every rule that denied when any denies, else a needs-approval naming every rule that needs the owner, else an allow naming every rule it passed; a rule that fails, decides outside the three outcomes, has no ID or version, or shares an ID fails the evaluation closed; a policy decision carries its outcome, its policy version and the rule IDs it matched, a deny or needs-approval names at least one rule, no rule is named twice, and only an allow or needs-approval names the lease's reservation.

## Context

Reason not stated beyond the decisions' own text

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices [...]. The owner sets each fief's parameters and writes no rule. Each policy decision names the rules that matched and the rule set's version. Rules the owner writes come in a later milestone, and the rule interface leaves room for them.
>
> If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent.

D-242, D-248, docs/DESIGN.md.
