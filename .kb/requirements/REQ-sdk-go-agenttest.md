---
title: An agent can be tested against the contract without a cluster
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-253
semantic_text: 'The Go SDK has a core that stands in for the real one in an agent''s tests: it wakes the agent over HTTP and refuses an intent without a limit price, in another currency than the lease''s or with any other part the contract doesn''t allow, prices of an instrument the fief neither lists nor holds or for days the contract doesn''t allow, and a call outside the running wake.'
rationale: 'A mistake in how an agent uses the contract should show in its own tests, before it holds money. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T18:01:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-B55A0CBE2A8034F8
    claim_text: 'The Go SDK has a core that stands in for the real one in an agent''s tests: it wakes the agent over HTTP and refuses an intent without a limit price, in another currency than the lease''s or with any other part the contract doesn''t allow, prices of an instrument the fief neither lists nor holds or for days the contract doesn''t allow, and a call outside the running wake'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 369
    subjects:
      - sdk_go.agenttest
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3e205502a18489f673af2bb7f1a99b61f1273cdef3731ac0281aff800e92df26
logic_claims:
  - CLAIM-B55A0CBE2A8034F8
id: REQ-sdk-go-agenttest
type: req
---
The Go SDK has a core that stands in for the real one in an agent's tests: it wakes the agent over HTTP and refuses an intent without a limit price, in another currency than the lease's or with any other part the contract doesn't allow, prices of an instrument the fief neither lists nor holds or for days the contract doesn't allow, and a call outside the running wake.

## Context

A mistake in how an agent uses the contract should show in its own tests, before it holds money. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26.