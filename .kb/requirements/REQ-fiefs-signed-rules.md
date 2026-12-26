---
title: The approval of a fief signs its rule set whole
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The content of an approval of a new fief must hold the canonical text of its rule set unchanged, that of a looser rule set the canonical text of the change with the version the owner saw, and that of a reactivation the text of the rule set in force and of the change it brings, if any; the core must take no text that isn't the one the fiefs write for what it says.
rationale: The owner decides which instruments an agent may trade and within what, so they sign it to the letter. That the rule set in force stands beside a change, for the owner to compare, and in a reactivation that brings none, is the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief to have the approvals of fiefs sign their rule sets, 2026-12-25
  recorded_at: '2026-12-25T06:21:30.446Z'
semantic_inventory:
  - claim_key: CLAIM-5AA2DC300F65EAEE
    claim_text: The content of an approval of a new fief must hold the canonical text of its rule set unchanged, that of a looser rule set the canonical text of the change with the version the owner saw, and that of a reactivation the text of the rule set in force and of the change it brings, if any
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 284
    subjects:
      - fiefs.signed_rules
  - claim_key: CLAIM-C6E6496FC02BEC1E
    claim_text: the core must take no text that isn't the one the fiefs write for what it says
    role: normative
    status: ontology_gap
    span:
      start: 286
      end: 364
    subjects:
      - fiefs.signed_rules
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 73d1264b773690791e77e216f5b759e996d3146ae766a4f65dfbb6286d29f4e5
logic_claims:
  - CLAIM-5AA2DC300F65EAEE
  - CLAIM-C6E6496FC02BEC1E
id: REQ-fiefs-signed-rules
type: req
---
The content of an approval of a new fief must hold the canonical text of its rule set unchanged, that of a looser rule set the canonical text of the change with the version the owner saw, and that of a reactivation the text of the rule set in force and of the change it brings, if any; the core must take no text that isn't the one the fiefs write for what it says.

## Context

The owner decides which instruments an agent may trade and within what, so they sign it to the letter. That the rule set in force stands beside a change, for the owner to compare, and in a reactivation that brings none, is the agent's design.

## Source

> what each approval must carry, unchanged: fief.new all terms and RuleSet.Canonical (without a rule set a fief can't be activated any more); a new kind for a looser rule set with RuleChange.Canonical and the version seen; fief.reapprove optionally with RuleChange.Canonical.

Coordinator session's brief to have the approvals of fiefs sign their rule sets, 2026-12-25; D-242, D-244, D-270.