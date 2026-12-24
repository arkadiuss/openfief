---
title: Each intent is judged by its fief's latest rule set, scope included, and the decision names the version
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-240
  - decision:D-242
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:46:19.789Z'
semantic_text: An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the maximum notional and the expiry hold for sales too; an intent at the expiry is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing; a policy decision names the version of the rule set and of each rule that read it.
rationale: D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 305061edb746d20cbde4bab532aea9eb01965ad037b653ed777887fd1b1aefbe
semantic_inventory:
  - claim_key: CLAIM-09A336CAA88EB132
    claim_text: An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules
    role: descriptive
    status: missing
    span:
      start: 0
      end: 126
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-FF13FFD0EECDA7CD
    claim_text: the maximum notional and the expiry hold for sales too
    role: descriptive
    status: missing
    span:
      start: 128
      end: 182
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-2C3E067957C91713
    claim_text: an intent at the expiry is denied
    role: normative
    status: ontology_gap
    span:
      start: 184
      end: 217
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-E89DF7ADA4CD9723
    claim_text: the parameters of every rule come from the latest rule set of the fief
    role: descriptive
    status: missing
    span:
      start: 219
      end: 289
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-E054B1A56F8E1493
    claim_text: an intent of a fief without a readable rule set is refused and stores nothing
    role: descriptive
    status: missing
    span:
      start: 291
      end: 368
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-B9A814AD733BA191
    claim_text: a policy decision names the version of the rule set and of each rule that read it
    role: descriptive
    status: missing
    span:
      start: 370
      end: 451
    subjects:
      - execution.fief_policy
logic_claims:
  - CLAIM-09A336CAA88EB132
  - CLAIM-FF13FFD0EECDA7CD
  - CLAIM-2C3E067957C91713
  - CLAIM-E89DF7ADA4CD9723
  - CLAIM-E054B1A56F8E1493
  - CLAIM-B9A814AD733BA191
id: REQ-execution-fief-scope-rules
type: req
---
An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the maximum notional and the expiry hold for sales too; an intent at the expiry is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing; a policy decision names the version of the rule set and of each rule that read it.

## Context

D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.