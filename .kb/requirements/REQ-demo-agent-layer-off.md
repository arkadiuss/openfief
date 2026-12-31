---
title: The demo's agent layer stays off until it is switched on, and keeps fitting the demo
status: open
firmness: exploratory
tags:
  - demo
  - tooling
  - decision:D-300
  - decision:D-307
  - decision:D-256
  - decision:D-184
  - decision:D-17
semantic_text: The demo's agent layer must stay out of the live demo until it is switched on there, and the check of the demo's manifests must build the demo with the layer all the same. In that build the demo must be loaded before the history is played, the core and the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for, and the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone. Once the layer is on, the check must refuse an image of OpenFief's that the deploy would not pin.
rationale: 'A deploy of main has to behave as before until the loader and the agents are released, and a layer that nobody builds stops fitting. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-300, D-307, D-256, D-184 and D-17 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T16:25:30.000Z'
semantic_inventory:
  - claim_key: CLAIM-8917D0A2A6855AF9
    claim_text: The demo's agent layer must stay out of the live demo until it is switched on there
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 83
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-78F3AB9CB42A05C0
    claim_text: the check of the demo's manifests must build the demo with the layer all the same
    role: normative
    status: ontology_gap
    span:
      start: 89
      end: 170
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-4A7468CFE95B52DE
    claim_text: In that build the demo must be loaded before the history is played, the core
    role: normative
    status: missing
    span:
      start: 172
      end: 248
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-222290D8F13CB685
    claim_text: the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for
    role: normative
    status: ontology_gap
    span:
      start: 253
      end: 383
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-DE3747EED281B682
    claim_text: the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone
    role: normative
    status: ontology_gap
    span:
      start: 389
      end: 527
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-2D928725BDD88B96
    claim_text: Once the layer is on, the check must refuse an image of OpenFief's that the deploy would not pin
    role: normative
    status: ontology_gap
    span:
      start: 529
      end: 625
    subjects:
      - demo.agent_layer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b15660a64b2c43741f6800d2c1824242d3e1343a883c7b6908ec51b006c61771
logic_claims:
  - CLAIM-8917D0A2A6855AF9
  - CLAIM-78F3AB9CB42A05C0
  - CLAIM-4A7468CFE95B52DE
  - CLAIM-222290D8F13CB685
  - CLAIM-DE3747EED281B682
  - CLAIM-2D928725BDD88B96
id: REQ-demo-agent-layer-off
type: req
---
The demo's agent layer must stay out of the live demo until it is switched on there, and the check of the demo's manifests must build the demo with the layer all the same. In that build the demo must be loaded before the history is played, the core and the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for, and the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone. Once the layer is on, the check must refuse an image of OpenFief's that the deploy would not pin.

## Context

A deploy of main has to behave as before until the loader and the agents are released, and a layer that nobody builds stops fitting. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-300, D-307, D-256, D-184 and D-17 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.