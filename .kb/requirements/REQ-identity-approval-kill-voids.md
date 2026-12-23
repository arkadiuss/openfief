---
title: A kill voids the approvals of its scope that were not acted on
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-245
  - decision:D-275
semantic_text: The core must let a kill void, in its own transaction, every approval for the records it names that is open, or approved and not used, so that an approval being finished at that moment changes nothing once the kill committed.
rationale: Nothing killed a moment ago can be approved or activated by an approval already under way. Which records are in a kill's scope, and what becomes of them, is the consumer's to say.
origin:
  kind: agent
  ref: design-decisions, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T21:39:24.555Z'
semantic_inventory:
  - claim_key: CLAIM-A5EEDB3684962F7D
    claim_text: The core must let a kill void, in its own transaction, every approval for the records it names that is open, or approved and not used, so that an approval being finished at that moment changes nothing once the kill committed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 224
    subjects:
      - approval.kill
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1278e30178245e855a9b49905761c04ace693656d21a67a600adec3064a6109f
logic_claims:
  - CLAIM-A5EEDB3684962F7D
id: REQ-identity-approval-kill-voids
type: req
---
The core must let a kill void, in its own transaction, every approval for the records it names that is open, or approved and not used, so that an approval being finished at that moment changes nothing once the kill committed.

## Context

Nothing killed a moment ago can be approved or activated by an approval already under way. Which records are in a kill's scope, and what becomes of them, is the consumer's to say.

## Source

> A kill voids every approval in its scope not yet acted on

D-275, docs/DESIGN.md.