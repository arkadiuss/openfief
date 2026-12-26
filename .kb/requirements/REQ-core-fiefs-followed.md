---
title: The wakes follow the active and the suspended fiefs, each with the horizon of its thesis's latest version
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: The core tells the agents' wakes which fiefs are active or suspended, and of a fief its agent, its state and the horizon of its thesis's latest version; it fails for an active fief whose thesis can't be read, says so apart when another try wouldn't help since the rows make no sense or the thesis is gone, and tells any other fief's state without a horizon then.
rationale: An agent woken for a thesis nobody can give it would act on nothing, while an agent whose fief is over has to be stopped whatever its thesis says.
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on fiefs whose records can't be read, 2026-12-25
  recorded_at: '2026-12-26T00:48:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-941C1D3A02CA27AD
    claim_text: The core tells the agents' wakes which fiefs are active or suspended, and of a fief its agent, its state and the horizon of its thesis's latest version
    role: descriptive
    status: missing
    span:
      start: 0
      end: 151
    subjects:
      - core.fiefs_followed
  - claim_key: CLAIM-8044227621F524AE
    claim_text: it fails for an active fief whose thesis can't be read, says so apart when another try wouldn't help since the rows make no sense or the thesis is gone, and tells any other fief's state without a horizon then
    role: normative
    status: missing
    span:
      start: 153
      end: 361
    subjects:
      - core.fiefs_followed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 19feadcdc67aa2b0a689d97fc06c86f9e094a54fe28858506ac2bb87d5c797c1
logic_claims:
  - CLAIM-941C1D3A02CA27AD
  - CLAIM-8044227621F524AE
id: REQ-core-fiefs-followed
type: req
---
The core tells the agents' wakes which fiefs are active or suspended, and of a fief its agent, its state and the horizon of its thesis's latest version; it fails for an active fief whose thesis can't be read, says so apart when another try wouldn't help since the rows make no sense or the thesis is gone, and tells any other fief's state without a horizon then.

## Context

An agent woken for a thesis nobody can give it would act on nothing, while an agent whose fief is over has to be stopped whatever its thesis says.

## Source

Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on fiefs whose records can't be read, 2026-12-25.