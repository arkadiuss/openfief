---
title: A reserved intent is routed at once, or by a later round, and once
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
  - decision:D-249
semantic_text: An intent that the rules reserve is routed when it is submitted; one that could not be routed stays reserved, its agent is told so, and a round over the waiting intents routes it later; an intent that fails in a round waits ten seconds, and then twice as long each time up to five minutes, and holds up no other fief; a waiting intent past its own expiry or its fief's scope's is released with its reservation and never routed, also when it awaits the owner; however many replicas route an intent at once, it is routed once.
rationale: An intent that a crash left reserved would hold its share of the lease for good, or be sent long after its agent decided on it.
origin:
  kind: agent
  ref: Author decisions D-240, D-243 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T23:58:02.000Z'
semantic_inventory:
  - claim_key: CLAIM-52A0C8DF878DB4F6
    claim_text: An intent that the rules reserve is routed when it is submitted
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 63
    subjects:
      - execution.router
  - claim_key: CLAIM-8A69550B95EAECFA
    claim_text: one that could not be routed stays reserved, its agent is told so, and a round over the waiting intents routes it later
    role: descriptive
    status: missing
    span:
      start: 65
      end: 184
    subjects:
      - execution.router
  - claim_key: CLAIM-C9FE7E718F059913
    claim_text: an intent that fails in a round waits ten seconds, and then twice as long each time up to five minutes, and holds up no other fief
    role: descriptive
    status: missing
    span:
      start: 186
      end: 316
    subjects:
      - execution.router
  - claim_key: CLAIM-BBC9A015FECFE75B
    claim_text: a waiting intent past its own expiry or its fief's scope's is released with its reservation and never routed, also when it awaits the owner
    role: normative
    status: ontology_gap
    span:
      start: 318
      end: 457
    subjects:
      - execution.router
  - claim_key: CLAIM-87CF82EDF312AA7F
    claim_text: however many replicas route an intent at once, it is routed once
    role: descriptive
    status: missing
    span:
      start: 459
      end: 523
    subjects:
      - execution.router
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: aca3a6c445248f5edbaccefe22f90cd26ecfbb734bf760daebec98d5a59680ae
logic_claims:
  - CLAIM-52A0C8DF878DB4F6
  - CLAIM-8A69550B95EAECFA
  - CLAIM-C9FE7E718F059913
  - CLAIM-BBC9A015FECFE75B
  - CLAIM-87CF82EDF312AA7F
id: REQ-execution-routed-once-reserved
type: req
---
An intent that the rules reserve is routed when it is submitted; one that could not be routed stays reserved, its agent is told so, and a round over the waiting intents routes it later; an intent that fails in a round waits ten seconds, and then twice as long each time up to five minutes, and holds up no other fief; a waiting intent past its own expiry or its fief's scope's is released with its reservation and never routed, also when it awaits the owner; however many replicas route an intent at once, it is routed once.

## Context

An intent that a crash left reserved would hold its share of the lease for good, or be sent long after its agent decided on it.

## Source

Author decisions D-240, D-243 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25.