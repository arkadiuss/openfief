---
title: An account's fee rule is either unset or a rule the owner set, if only to zero, and every reader is told which
status: open
firmness: default
tags:
  - valuation
  - decision:D-78
  - decision:D-291
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:23.139Z'
rationale: D-291 needs the owner to have set the rule, if only to zero, so zero can't stand for never set.
semantic_text: An account's fee rule is unset until the owner sets one, and a rule that charges nothing counts as set; the store, the account service, the read API and the account's page tell an unset rule from a rule that charges nothing; a sale on an account whose rule is unset is estimated to cost nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2aa3b06fc4dd467fcd805fd89b765135e30a7a4006701d3acebdf7dfc101aba6
semantic_inventory:
  - claim_key: CLAIM-0979D280ABDB4507
    claim_text: An account's fee rule is unset until the owner sets one, and a rule that charges nothing counts as set
    role: descriptive
    status: missing
    span:
      start: 0
      end: 102
    subjects:
      - jurisdiction.fee_rule_set
  - claim_key: CLAIM-2F6A8DA978178F3A
    claim_text: the store, the account service, the read API and the account's page tell an unset rule from a rule that charges nothing
    role: descriptive
    status: missing
    span:
      start: 104
      end: 223
    subjects:
      - jurisdiction.fee_rule_set
  - claim_key: CLAIM-E17138EE1340C8CC
    claim_text: a sale on an account whose rule is unset is estimated to cost nothing
    role: descriptive
    status: missing
    span:
      start: 225
      end: 294
    subjects:
      - jurisdiction.fee_rule_set
logic_claims:
  - CLAIM-0979D280ABDB4507
  - CLAIM-2F6A8DA978178F3A
  - CLAIM-E17138EE1340C8CC
id: REQ-valuation-fee-rule-set
type: req
---
An account's fee rule is unset until the owner sets one, and a rule that charges nothing counts as set; the store, the account service, the read API and the account's page tell an unset rule from a rule that charges nothing; a sale on an account whose rule is unset is estimated to cost nothing.

## Context

The rule was already stored only when it was set; readers got the zero rule for both.

## Source

D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them.