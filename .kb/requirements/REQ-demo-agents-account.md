---
title: The demo has an account for agents with the cash its broker has
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-300
semantic_text: The demo dataset must have an account kept for agents at a made-up broker, in the offensive sleeve, whose opening cash is what the simulated broker opens it with. The Ask box's bench must leave that account out of its portfolio.
rationale: 'Any difference between the ledger and the broker stops the agents'' orders, and the bench''s recorded answers were graded on a portfolio without the account. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:58:14.000Z'
semantic_inventory:
  - claim_key: CLAIM-BDB99322502A98EC
    claim_text: The demo dataset must have an account kept for agents at a made-up broker, in the offensive sleeve, whose opening cash is what the simulated broker opens it with
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 161
    subjects:
      - demo.agents_account
  - claim_key: CLAIM-84947BB49D4CC08C
    claim_text: The Ask box's bench must leave that account out of its portfolio
    role: normative
    status: ontology_gap
    span:
      start: 163
      end: 227
    subjects:
      - demo.agents_account
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 15d3fcca82f9836579f5f4b38491267fa7ca462467d6dbcd648e1ad0be62494c
logic_claims:
  - CLAIM-BDB99322502A98EC
  - CLAIM-84947BB49D4CC08C
id: REQ-demo-agents-account
type: req
---
The demo dataset must have an account kept for agents at a made-up broker, in the offensive sleeve, whose opening cash is what the simulated broker opens it with. The Ask box's bench must leave that account out of its portfolio.

## Context

Any difference between the ledger and the broker stops the agents' orders, and the bench's recorded answers were graded on a portfolio without the account. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.