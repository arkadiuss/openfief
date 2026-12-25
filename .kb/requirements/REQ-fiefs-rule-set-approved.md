---
title: A fief is activated only with a rule set its own approval gave it, and every version is kept
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-161
  - decision:D-239
  - decision:D-240
  - decision:D-244
  - decision:D-265
  - decision:D-275
  - decision:D-276
  - decision:D-270
origin:
  kind: agent
  ref: Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-25T02:20:12.706Z'
semantic_text: A fief is approved together with its rule set in one transaction on one approval; a fief whose present approval gave it no rule set isn't activated; the rule set of an approval that was voided doesn't count, nor is an intent judged by it; a rule set whose expiry has come isn't approved with a new fief; a tighter rule set is stored in the owner's session without an approval; a looser one is stored on an approval that is used once; a change is refused when another version than the one the owner saw holds; a rule set that can't be read counts as none, so any other needs an approval and gets the next version; a reactivation may bring a rule set, looser or tighter, on the approval it has already, and stores it in the same transaction with an event of its own; a fief without a rule set in force is reactivated only with one; every version of a rule set is kept and none is changed or deleted; the migration gives no rule set to a fief stored before.
rationale: The owner's one signature covers the fief and what its agent may do, so neither may come without the other, and a decision that names a version has to find it later.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b61429a09c1c4f18ddd0114642cc270b9b42d1d6c1ee2f4a134d55d4c76a2f4f
semantic_inventory:
  - claim_key: CLAIM-CA5A6D543184DB81
    claim_text: A fief is approved together with its rule set in one transaction on one approval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 80
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-B61023FA42C6277F
    claim_text: a fief whose present approval gave it no rule set isn't activated
    role: descriptive
    status: missing
    span:
      start: 82
      end: 147
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-D7EDF1B56B1A9D75
    claim_text: the rule set of an approval that was voided doesn't count, nor is an intent judged by it
    role: descriptive
    status: missing
    span:
      start: 149
      end: 237
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-642FD17411C3D782
    claim_text: a rule set whose expiry has come isn't approved with a new fief
    role: descriptive
    status: missing
    span:
      start: 239
      end: 302
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-6A4861222262488A
    claim_text: a tighter rule set is stored in the owner's session without an approval
    role: descriptive
    status: missing
    span:
      start: 304
      end: 375
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-1BF8FBA8125143BF
    claim_text: a looser one is stored on an approval that is used once
    role: descriptive
    status: missing
    span:
      start: 377
      end: 432
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-D47D9FEF4E4E6A66
    claim_text: a change is refused when another version than the one the owner saw holds
    role: normative
    status: ontology_gap
    span:
      start: 434
      end: 507
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-A36A6D002613EE4C
    claim_text: a rule set that can't be read counts as none, so any other needs an approval and gets the next version
    role: normative
    status: missing
    span:
      start: 509
      end: 611
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-B0102D56F740059B
    claim_text: a reactivation may bring a rule set, looser or tighter, on the approval it has already, and stores it in the same transaction with an event of its own
    role: descriptive
    status: missing
    span:
      start: 613
      end: 763
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-F473F3539C2AF571
    claim_text: a fief without a rule set in force is reactivated only with one
    role: descriptive
    status: missing
    span:
      start: 765
      end: 828
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-CB2A2DC375EA9518
    claim_text: every version of a rule set is kept and none is changed or deleted
    role: descriptive
    status: missing
    span:
      start: 830
      end: 896
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-DCCFF65EF087D969
    claim_text: the migration gives no rule set to a fief stored before
    role: normative
    status: ontology_gap
    span:
      start: 898
      end: 953
    subjects:
      - fiefs.rule_set_approval
logic_claims:
  - CLAIM-CA5A6D543184DB81
  - CLAIM-B61023FA42C6277F
  - CLAIM-D7EDF1B56B1A9D75
  - CLAIM-642FD17411C3D782
  - CLAIM-6A4861222262488A
  - CLAIM-1BF8FBA8125143BF
  - CLAIM-D47D9FEF4E4E6A66
  - CLAIM-A36A6D002613EE4C
  - CLAIM-B0102D56F740059B
  - CLAIM-F473F3539C2AF571
  - CLAIM-CB2A2DC375EA9518
  - CLAIM-DCCFF65EF087D969
id: REQ-fiefs-rule-set-approved
type: req
---
A fief is approved together with its rule set in one transaction on one approval; a fief whose present approval gave it no rule set isn't activated; the rule set of an approval that was voided doesn't count, nor is an intent judged by it; a rule set whose expiry has come isn't approved with a new fief; a tighter rule set is stored in the owner's session without an approval; a looser one is stored on an approval that is used once; a change is refused when another version than the one the owner saw holds; a rule set that can't be read counts as none, so any other needs an approval and gets the next version; a reactivation may bring a rule set, looser or tighter, on the approval it has already, and stores it in the same transaction with an event of its own; a fief without a rule set in force is reactivated only with one; every version of a rule set is kept and none is changed or deleted; the migration gives no rule set to a fief stored before.

## Context

The owner's one signature covers the fief and what its agent may do, so neither may come without the other, and a decision that names a version has to find it later. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.