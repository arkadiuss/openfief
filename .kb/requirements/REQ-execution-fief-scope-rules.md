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
  recorded_at: '2026-12-25T09:56:40.585Z'
semantic_text: An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the instruments and the maximum notional are for buys alone, so a fief sells all it holds in one order, also of an instrument taken off its list; the sides and the expiry hold for sales too; an intent at the expiry is denied; a buy of another symbol of a listed ISIN is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing but its attempt; an intent that waits at the scope's expiry is released when it is about to be routed or its owner approves it; an order routed before the scope's expiry still goes out; a policy decision names the version of the rule set and of each rule that read it.
rationale: D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 62814a5c84d97e175e29e40ffd6a815669a350d94cc0f8fe0265e0c6ed219c3f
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
  - claim_key: CLAIM-93E248132BBF15C0
    claim_text: an intent that waits at the scope's expiry is released when it is about to be routed or its owner approves it
    role: normative
    status: ontology_gap
    span:
      start: 573
      end: 682
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-7EB5381077B8C7F6
    claim_text: an order routed before the scope's expiry still goes out
    role: normative
    status: ontology_gap
    span:
      start: 684
      end: 740
    subjects:
      - execution.fief_policy
  - claim_key: CLAIM-B9A814AD733BA191
    claim_text: a policy decision names the version of the rule set and of each rule that read it
    role: descriptive
    status: missing
    span:
      start: 742
      end: 823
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
  - CLAIM-93E248132BBF15C0
  - CLAIM-7EB5381077B8C7F6
  - CLAIM-B9A814AD733BA191
id: REQ-execution-fief-scope-rules
type: req
---
An intent is checked against the sides, the maximum notional and the expiry of its fief's scope as well as the pre-trade rules; the instruments and the maximum notional are for buys alone, so a fief sells all it holds in one order, also of an instrument taken off its list; the sides and the expiry hold for sales too; an intent at the expiry is denied; a buy of another symbol of a listed ISIN is denied; the parameters of every rule come from the latest rule set of the fief; an intent of a fief without a readable rule set is refused and stores nothing but its attempt; an intent that waits at the scope's expiry is released when it is about to be routed or its owner approves it; an order routed before the scope's expiry still goes out; a policy decision names the version of the rule set and of each rule that read it.

## Context

D-240 checks every intent against the scope before anything else, and a decision nobody can trace to its parameters can't be explained later. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.