---
title: The scripted agent ends each wake with a review of facts
status: open
firmness: exploratory
tags:
  - plugins
  - decision:D-298
  - decision:D-233
semantic_text: The scripted agent must end each wake it finishes with a review made of that wake's facts and its script's rules, that claims no judgment of the thesis, and failing to write it must fail nothing.
rationale: D-298 has an agent write a review in a wake, and the demo's agent is a script with no model. This requirement is exploratory, for the author to confirm.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T21:02:16.000Z'
semantic_inventory:
  - claim_key: CLAIM-1F3321A56BC3CE95
    claim_text: The scripted agent must end each wake it finishes with a review made of that wake's facts and its script's rules, that claims no judgment of the thesis, and failing to write it must fail nothing
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 194
    subjects:
      - plugins.agent_scripted_review
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 84ddec01caaf07cac585405023f2620d4996dfc1127bba241b2e90da34b36a8e
logic_claims:
  - CLAIM-1F3321A56BC3CE95
id: REQ-plugins-agent-scripted-review
type: req
---
The scripted agent must end each wake it finishes with a review made of that wake's facts and its script's rules, that claims no judgment of the thesis, and failing to write it must fail nothing.

## Context

D-298 has an agent write a review in a wake, and the demo's agent is a script with no model. This requirement is exploratory, for the author to confirm.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.