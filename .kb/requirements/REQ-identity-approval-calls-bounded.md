---
title: Calls to takers and enders are bounded over all kinds
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections, the number of kinds or two, whichever is most, and always fewer than it has connections.
rationale: The second security review of approvals (2026-12-24) found that calls that hang were counted for each kind alone, so with a few kinds they could take every connection. The third found that two kinds that hang then stopped every other, so there are at least as many calls as kinds. The quarter is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:06:05.601Z'
semantic_inventory:
  - claim_key: CLAIM-5656FA73CDC0039E
    claim_text: The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections, the number of kinds or two, whichever is most, and always fewer than it has connections
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 231
    subjects:
      - identity.approval_calls
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9bc2731856618cd5fd19aa8cc700a5b6173700a64284b36714f5d4718a682667
logic_claims:
  - CLAIM-5656FA73CDC0039E
id: REQ-identity-approval-calls-bounded
type: req
---
The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections, the number of kinds or two, whichever is most, and always fewer than it has connections.

## Context

The second security review of approvals (2026-12-24) found that calls that hang were counted for each kind alone, so with a few kinds they could take every connection. The third found that two kinds that hang then stopped every other, so there are at least as many calls as kinds. The quarter is the agent's choice.

## Source

> Callbacks run within one process-wide bound that counts tries in flight, well below the pool size.

Coordinator session's brief, 2026-12-24, after the second security review (finding 3).