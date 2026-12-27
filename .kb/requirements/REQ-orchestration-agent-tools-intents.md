---
title: An agent is told of its own intents, and no reason nobody knows
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
  - decision:D-283
  - decision:D-307
semantic_text: An agent must find only the intents its own install sent, by the IDs it gave them, and no event may name another's; must be told why one ended only where the core has stored it; and nothing it wrote may be in a log line.
rationale: 'Another install is another agent (D-307), and a wrong reason would mislead an agent that decides by it (GR-12 for the logs). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-406E15943C9F9FEC
    claim_text: An agent must find only the intents its own install sent, by the IDs it gave them, and no event may name another's
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 114
    subjects:
      - orchestration.order_news
  - claim_key: CLAIM-417405B7ADCB6AE3
    claim_text: must be told why one ended only where the core has stored it
    role: normative
    status: ontology_gap
    span:
      start: 116
      end: 176
    subjects:
      - orchestration.order_news
  - claim_key: CLAIM-1191ABD4BC1C19F6
    claim_text: and nothing it wrote may be in a log line
    role: descriptive
    status: missing
    span:
      start: 178
      end: 219
    subjects:
      - orchestration.order_news
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8f08914b3849afc6ee90ea0dc82faa988e5855f184f3b0b77c2b8070026d14e4
logic_claims:
  - CLAIM-406E15943C9F9FEC
  - CLAIM-417405B7ADCB6AE3
  - CLAIM-1191ABD4BC1C19F6
id: REQ-orchestration-agent-tools-intents
type: req
---
An agent must find only the intents its own install sent, by the IDs it gave them, and no event may name another's; must be told why one ended only where the core has stored it; and nothing it wrote may be in a log line.

## Context

Another install is another agent (D-307), and a wrong reason would mislead an agent that decides by it (GR-12 for the logs). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.