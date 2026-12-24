---
title: An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
  - decision:D-249
  - decision:D-277
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:29.268Z'
semantic_text: An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written; one past its own expiry is neither approved nor routed; the intents of every fief that hold a reservation and are no order yet are listed with their expiry.
rationale: The quote and the agent's other intents may have moved while the intent waited (D-277) or while a process was down, and what can't be read never passes as allowed (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6ee89e7b2cb70acf057fd6186abe90cc895a9fa378133e8666eee185f8ae0e11
semantic_inventory:
  - claim_key: CLAIM-B51834DBF08AA0BB
    claim_text: An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 156
    subjects:
      - execution.approval_recheck
  - claim_key: CLAIM-953FF504F332B708
    claim_text: one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written
    role: normative
    status: ontology_gap
    span:
      start: 158
      end: 273
    subjects:
      - execution.approval_recheck
  - claim_key: CLAIM-2B6AF69A80EA27ED
    claim_text: one past its own expiry is neither approved nor routed
    role: descriptive
    status: missing
    span:
      start: 275
      end: 329
    subjects:
      - execution.approval_recheck
  - claim_key: CLAIM-2CED62CECD0686BB
    claim_text: the intents of every fief that hold a reservation and are no order yet are listed with their expiry
    role: descriptive
    status: missing
    span:
      start: 331
      end: 430
    subjects:
      - execution.approval_recheck
logic_claims:
  - CLAIM-B51834DBF08AA0BB
  - CLAIM-953FF504F332B708
  - CLAIM-2B6AF69A80EA27ED
  - CLAIM-2CED62CECD0686BB
id: REQ-execution-approval-rechecks-rules
type: req
---
An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written; one past its own expiry is neither approved nor routed; the intents of every fief that hold a reservation and are no order yet are listed with their expiry.

## Context

The quote and the agent's other intents may have moved while the intent waited (D-277) or while a process was down, and what can't be read never passes as allowed (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.