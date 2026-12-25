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
  recorded_at: '2026-12-25T09:46:22.526Z'
semantic_text: An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the instruments and the maximum notional are for buys alone, so a fief sells all it holds in one order, also of an instrument taken off its list; the sides and the expiry hold for sales too; an intent at the expiry is denied; a buy of another symbol of a listed ISIN is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing but its attempt; an intent expires no later than the rule set it was submitted under; a policy decision names the version of the rule set and of each rule that read it.
rationale: D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5b9b95da0a9f05be17e2888ecf6efdd0254862977d57465a95cee4edb3afbbfc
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
  - claim_key: CLAIM-0B21F37847454E0A
    claim_text: the instruments and the maximum notional are for buys alone, so a fief sells all it holds in one order, also of an instrument taken off its list
    role: descriptive
    status: missing
    span:
      start: 128
      end: 272
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-CC97393B03D937C6
    claim_text: the sides and the expiry hold for sales too
    role: descriptive
    status: missing
    span:
      start: 274
      end: 317
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-2C3E067957C91713
    claim_text: an intent at the expiry is denied
    role: normative
    status: ontology_gap
    span:
      start: 319
      end: 352
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-B5E04E0CCC574FCE
    claim_text: a buy of another symbol of a listed ISIN is denied
    role: normative
    status: ontology_gap
    span:
      start: 354
      end: 404
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-E89DF7ADA4CD9723
    claim_text: the parameters of every rule come from the latest rule set of the fief
    role: descriptive
    status: missing
    span:
      start: 406
      end: 476
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-02A61713E746A9EB
    claim_text: an intent of a fief without a readable rule set is refused and stores nothing but its attempt
    role: descriptive
    status: missing
    span:
      start: 478
      end: 571
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-57F47DC2C70A39BF
    claim_text: an intent expires no later than the rule set it was submitted under
    role: descriptive
    status: missing
    span:
      start: 573
      end: 640
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-B9A814AD733BA191
    claim_text: a policy decision names the version of the rule set and of each rule that read it
    role: descriptive
    status: missing
    span:
      start: 642
      end: 723
    subjects:
      - execution.fief_policy
logic_claims:
  - CLAIM-09A336CAA88EB132
  - CLAIM-0B21F37847454E0A
  - CLAIM-CC97393B03D937C6
  - CLAIM-2C3E067957C91713
  - CLAIM-B5E04E0CCC574FCE
  - CLAIM-E89DF7ADA4CD9723
  - CLAIM-02A61713E746A9EB
  - CLAIM-57F47DC2C70A39BF
  - CLAIM-B9A814AD733BA191
id: REQ-execution-fief-scope-rules
type: req
---
An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the instruments and the maximum notional are for buys alone, so a fief sells all it holds in one order, also of an instrument taken off its list; the sides and the expiry hold for sales too; an intent at the expiry is denied; a buy of another symbol of a listed ISIN is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing but its attempt; an intent expires no later than the rule set it was submitted under; a policy decision names the version of the rule set and of each rule that read it.

## Context

D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.