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
origin:
  kind: agent
  ref: Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:46:09.420Z'
semantic_text: A fief is approved together with its rule set in one transaction on one approval; a fief whose present approval gave it no rule set isn't activated; the rule set of an approval that was voided doesn't count; a rule set whose expiry has come isn't approved with a new fief; a tighter rule set is stored in the owner's session without an approval; a looser one is stored on an approval that is used once; every version of a rule set is kept and none is changed or deleted; the migration gives no rule set to a fief stored before.
rationale: The owner's one signature covers the fief and what its agent may do, so neither may come without the other, and a decision that names a version has to find it later.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0124c2432cf4e65042df4279de219e6e22da38324cbbec4a32c5278e2675d8b3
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
  - claim_key: CLAIM-56E84996F2665927
    claim_text: the rule set of an approval that was voided doesn't count
    role: descriptive
    status: missing
    span:
      start: 149
      end: 206
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-642FD17411C3D782
    claim_text: a rule set whose expiry has come isn't approved with a new fief
    role: descriptive
    status: missing
    span:
      start: 208
      end: 271
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-6A4861222262488A
    claim_text: a tighter rule set is stored in the owner's session without an approval
    role: descriptive
    status: missing
    span:
      start: 273
      end: 344
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-1BF8FBA8125143BF
    claim_text: a looser one is stored on an approval that is used once
    role: descriptive
    status: missing
    span:
      start: 346
      end: 401
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-CB2A2DC375EA9518
    claim_text: every version of a rule set is kept and none is changed or deleted
    role: descriptive
    status: missing
    span:
      start: 403
      end: 469
    subjects:
      - fiefs.rule_set_approval
  - claim_key: CLAIM-DCCFF65EF087D969
    claim_text: the migration gives no rule set to a fief stored before
    role: normative
    status: ontology_gap
    span:
      start: 471
      end: 526
    subjects:
      - fiefs.rule_set_approval
logic_claims:
  - CLAIM-CA5A6D543184DB81
  - CLAIM-B61023FA42C6277F
  - CLAIM-56E84996F2665927
  - CLAIM-642FD17411C3D782
  - CLAIM-6A4861222262488A
  - CLAIM-1BF8FBA8125143BF
  - CLAIM-CB2A2DC375EA9518
  - CLAIM-DCCFF65EF087D969
id: REQ-fiefs-rule-set-approved
type: req
---
A fief is approved together with its rule set in one transaction on one approval; a fief whose present approval gave it no rule set isn't activated; the rule set of an approval that was voided doesn't count; a rule set whose expiry has come isn't approved with a new fief; a tighter rule set is stored in the owner's session without an approval; a looser one is stored on an approval that is used once; every version of a rule set is kept and none is changed or deleted; the migration gives no rule set to a fief stored before.

## Context

The owner's one signature covers the fief and what its agent may do, so neither may come without the other, and a decision that names a version has to find it later. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.