---
title: A version that passed no agent eval only drafts
status: open
firmness: exploratory
tags:
  - fiefs
  - execution
  - decision:D-256
  - decision:D-307
semantic_text: A fief must have a mode beyond draft_only, and its agent's intents must be taken, routed and approved, only while the image that the agent runs has the exact digest of one of the scripted agent's named in the core's settings and the fief's account is at the simulated broker; none is named by default, and while that can't be told nothing is taken or routed.
rationale: 'D-256 lets a version trade only once it has passed the agent eval, but for OpenFief''s scripted agent. Nothing records a passed eval yet, and an upgrade needs no new approval (D-307), so each step asks again. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's ruling on the scripted agent, 2026-12-26
  recorded_at: '2026-12-27T02:23:01.000Z'
semantic_inventory:
  - claim_key: CLAIM-6FFA0F7CC51FD7E7
    claim_text: A fief must have a mode beyond draft_only
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 41
    subjects:
      - fiefs.unproven_version
  - claim_key: CLAIM-401D9AD1CF4E9E73
    claim_text: its agent's intents must be taken, routed and approved, only while the image that the agent runs has the exact digest of one of the scripted agent's named in the core's settings and the fief's account is at the simulated broker
    role: normative
    status: ontology_gap
    span:
      start: 47
      end: 274
    subjects:
      - fiefs.unproven_version
  - claim_key: CLAIM-91069DE801A0E3BC
    claim_text: none is named by default, and while that can't be told nothing is taken or routed
    role: normative
    status: ontology_gap
    span:
      start: 276
      end: 357
    subjects:
      - fiefs.unproven_version
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0179f8f219eba2421442c18d06b83239da868747861af0a4b3158948808e829c
logic_claims:
  - CLAIM-6FFA0F7CC51FD7E7
  - CLAIM-401D9AD1CF4E9E73
  - CLAIM-91069DE801A0E3BC
id: REQ-fiefs-unproven-version-drafts
type: req
---
A fief must have a mode beyond draft_only, and its agent's intents must be taken, routed and approved, only while the image that the agent runs has the exact digest of one of the scripted agent's named in the core's settings and the fief's account is at the simulated broker; none is named by default, and while that can't be told nothing is taken or routed.

## Context

D-256 lets a version trade only once it has passed the agent eval, but for OpenFief's scripted agent. Nothing records a passed eval yet, and an upgrade needs no new approval (D-307), so each step asks again. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's ruling on the scripted agent, 2026-12-26.