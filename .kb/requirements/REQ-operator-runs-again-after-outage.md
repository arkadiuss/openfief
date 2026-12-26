---
title: An outage doesn't turn a waiting upgrade into a stop
status: open
firmness: exploratory
tags:
  - plugins
  - decision:D-16
  - decision:D-27
semantic_text: While nothing of a plugin runs for a reason that may pass on its own, the operator must keep the version that ran in status.lastDeployed, apart from status.deployed, and go back to it under the rules of any earlier version.
rationale: 'Without it a short outage during an upgrade''s approval stops the plugin until the owner approves the upgrade, and an agent''s fief with it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-16 and D-27 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T18:52:22.000Z'
semantic_inventory:
  - claim_key: CLAIM-F9049B0A346270AD
    claim_text: While nothing of a plugin runs for a reason that may pass on its own, the operator must keep the version that ran in status.lastDeployed, apart from status.deployed, and go back to it under the rules of any earlier version
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 222
    subjects:
      - operator.outage_fallback
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7c06e5c010ea414b55d5b9e009f14deda69920112adf997eb5f4214504d8a111
logic_claims:
  - CLAIM-F9049B0A346270AD
id: REQ-operator-runs-again-after-outage
type: req
---
While nothing of a plugin runs for a reason that may pass on its own, the operator must keep the version that ran in status.lastDeployed, apart from status.deployed, and go back to it under the rules of any earlier version.

## Context

Without it a short outage during an upgrade's approval stops the plugin until the owner approves the upgrade, and an agent's fief with it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-16 and D-27 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26.