---
title: The simulated broker repeats an order's client reference with everything it reports of the order
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-233
  - decision:D-234
  - decision:D-263
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:30.617Z'
semantic_text: The simulated broker repeats an order's client reference with everything it reports of the order; the simulated broker says that it rejected an order only when it made none and never will; it returns the events after a cursor in the order they happened, and all of them for a cursor it doesn't know; an order placed at the broker directly has no reference and is reported by its fill alone.
rationale: The gateway and the agent mustn't be able to tell the simulated broker from another, so that what works on paper works the same way elsewhere.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 800825c8fb8dffb10e6a7ce75c2305d49fd7ed8e8ecb1472e72cc413c45bbfc2
semantic_inventory:
  - claim_key: CLAIM-2BC7786D4A457784
    claim_text: The simulated broker repeats an order's client reference with everything it reports of the order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 96
    subjects:
      - execution.simulated_broker_connection
  - claim_key: CLAIM-822E8289B89850FE
    claim_text: the simulated broker says that it rejected an order only when it made none and never will
    role: normative
    status: ontology_gap
    span:
      start: 98
      end: 187
    subjects:
      - execution.simulated_broker_connection
  - claim_key: CLAIM-528CBA1A680E8BA6
    claim_text: it returns the events after a cursor in the order they happened, and all of them for a cursor it doesn't know
    role: descriptive
    status: missing
    span:
      start: 189
      end: 298
    subjects:
      - execution.simulated_broker_connection
  - claim_key: CLAIM-95399AF575905F6C
    claim_text: an order placed at the broker directly has no reference and is reported by its fill alone
    role: descriptive
    status: missing
    span:
      start: 300
      end: 389
    subjects:
      - execution.simulated_broker_connection
logic_claims:
  - CLAIM-2BC7786D4A457784
  - CLAIM-822E8289B89850FE
  - CLAIM-528CBA1A680E8BA6
  - CLAIM-95399AF575905F6C
id: REQ-execution-simulated-broker-connection
type: req
---
The simulated broker repeats an order's client reference with everything it reports of the order; the simulated broker says that it rejected an order only when it made none and never will; it returns the events after a cursor in the order they happened, and all of them for a cursor it doesn't know; an order placed at the broker directly has no reference and is reported by its fill alone.

## Context

The gateway and the agent mustn't be able to tell the simulated broker from another, so that what works on paper works the same way elsewhere. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24.