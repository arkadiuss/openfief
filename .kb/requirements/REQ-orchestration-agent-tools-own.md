---
title: A tool call reaches the caller's own fief alone
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-240
  - decision:D-253
semantic_text: A call must be answered only within a wake of the caller's own agent, for a fief leased to the calling install, and passed through what refuses an agent's calls; anything of another's must read like what doesn't exist.
rationale: 'An agent names no fief, so it can''t ask about another (D-240), and an answer that differs would tell it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-53B768D3A45797D8
    claim_text: A call must be answered only within a wake of the caller's own agent, for a fief leased to the calling install, and passed through what refuses an agent's calls
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 160
    subjects:
      - orchestration.tool_boundary
  - claim_key: CLAIM-45B7C46644A109BD
    claim_text: anything of another's must read like what doesn't exist
    role: normative
    status: ontology_gap
    span:
      start: 162
      end: 217
    subjects:
      - orchestration.tool_boundary
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 57b672b34bbb8898af28cba17307c143c3efcc8abb64d26d37fc0c71a28bcc26
logic_claims:
  - CLAIM-53B768D3A45797D8
  - CLAIM-45B7C46644A109BD
id: REQ-orchestration-agent-tools-own
type: req
---
A call must be answered only within a wake of the caller's own agent, for a fief leased to the calling install, and passed through what refuses an agent's calls; anything of another's must read like what doesn't exist.

## Context

An agent names no fief, so it can't ask about another (D-240), and an answer that differs would tell it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.