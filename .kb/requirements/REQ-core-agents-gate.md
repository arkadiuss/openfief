---
title: The core says that agents may run only while the switch, the toggle and SpiceDB say so
status: open
firmness: exploratory
tags:
  - core
  - agents
semantic_text: The core must say that agents may run only while the switch for agents and models and the Agents toggle are on and SpiceDB answers a check of an agent's rights, and must otherwise say why not.
rationale: One place answers, so that waking an agent, starting its pod and activating a fief can't each decide it differently. What the core can't tell counts as no.
origin:
  kind: agent
  ref: The coordinator session's brief on an agent's rights, 2026-12-24
  recorded_at: '2026-12-24T16:53:26.036Z'
semantic_inventory:
  - claim_key: CLAIM-33142E9EE6F6A481
    claim_text: The core must say that agents may run only while the switch for agents and models and the Agents toggle are on and SpiceDB answers a check of an agent's rights, and must otherwise say why not
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 191
    subjects:
      - core.agents_gate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8f73261530194e01fddd8b75544d6b00007841c80aebca1928ba02a8b5649d12
logic_claims:
  - CLAIM-33142E9EE6F6A481
id: REQ-core-agents-gate
type: req
---
The core must say that agents may run only while the switch for agents and models and the Agents toggle are on and SpiceDB answers a check of an agent's rights, and must otherwise say why not.

## Context

One place answers, so that waking an agent, starting its pod and activating a fief can't each decide it differently. What the core can't tell counts as no.

## Source

The coordinator session's brief, 2026-12-24, on D-163, D-261, D-212 and D-240: an agent is a principal of its own that may act on its own fief and thesis and nothing else, only under SpiceDB; a core on the grants table refuses to start any and says why; the toggle is off by default and unknown counts as off.