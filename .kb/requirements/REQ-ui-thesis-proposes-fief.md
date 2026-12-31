---
title: A draft thesis leads to the page that proposes a fief on it, or says that no agent can work on it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-229
  - decision:D-239
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T15:01:28.469Z'
semantic_text: The page of a draft thesis leads to the page that proposes a fief on that thesis; while the core takes no fief it says that no agent can work on it.
rationale: A thesis is what an agent works on, so the owner starts from it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ff08a9df8b63e92c72a840afe784e46144f0bd3fe604d24b6ca1c55a2ecaebfd
semantic_inventory:
  - claim_key: CLAIM-55FFFB39FF4FCD13
    claim_text: The page of a draft thesis leads to the page that proposes a fief on that thesis
    role: descriptive
    status: missing
    span:
      start: 0
      end: 80
    subjects:
      - ui.thesis_proposes_fief
  - claim_key: CLAIM-AC70A753B86E9B05
    claim_text: while the core takes no fief it says that no agent can work on it
    role: descriptive
    status: missing
    span:
      start: 82
      end: 147
    subjects:
      - ui.thesis_proposes_fief
logic_claims:
  - CLAIM-55FFFB39FF4FCD13
  - CLAIM-AC70A753B86E9B05
id: REQ-ui-thesis-proposes-fief
type: req
---
The page of a draft thesis leads to the page that proposes a fief on that thesis; while the core takes no fief it says that no agent can work on it.

## Context

A thesis is what an agent works on, so the owner starts from it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.