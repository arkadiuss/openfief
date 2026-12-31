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
semantic_text: The live demo must include its agent's layer. In it the demo must be loaded before the history is played, the core and the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for, and the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone. The check of the demo's manifests must refuse an image of OpenFief's that the deploy would not pin.
rationale: 'A layer that fits badly stops the demo''s agent. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
semantic_inventory:
  - claim_key: CLAIM-C9E87F8415F25FF1
    claim_text: The live demo must include its agent's layer
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 44
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-B44620118213784F
    claim_text: In it the demo must be loaded before the history is played, the core
    role: normative
    status: missing
    span:
      start: 46
      end: 114
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-222290D8F13CB685
    claim_text: the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 249
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-DE3747EED281B682
    claim_text: the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone
    role: normative
    status: ontology_gap
    span:
      start: 255
      end: 393
    subjects:
      - demo.agent_layer
  - claim_key: CLAIM-F42D61D9C8039E17
    claim_text: The check of the demo's manifests must refuse an image of OpenFief's that the deploy would not pin
    role: normative
    status: ontology_gap
    span:
      start: 395
      end: 493
    subjects:
      - demo.agent_layer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 515839bf2657a1849e59f804045456bdc7f148f6e790d1783ce07383796fd75e
logic_claims:
  - CLAIM-C9E87F8415F25FF1
  - CLAIM-B44620118213784F
  - CLAIM-222290D8F13CB685
  - CLAIM-DE3747EED281B682
  - CLAIM-F42D61D9C8039E17
id: REQ-demo-agent-layer-off
type: req
---
The live demo must include its agent's layer. In it the demo must be loaded before the history is played, the core and the history must name the digest of the image that the agent's Plugin runs, the grant must approve exactly what the agent asks for, and the seed Job must be able to read that one Plugin and no other resource, with the API server's token in the container of the history alone. The check of the demo's manifests must refuse an image of OpenFief's that the deploy would not pin.

## Context

A layer that fits badly stops the demo's agent. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's.