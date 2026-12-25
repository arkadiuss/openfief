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
  recorded_at: '2026-12-25T15:54:13.531Z'
semantic_text: An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written; one past its own expiry is neither approved nor routed; the intents of every fief that hold a reservation and are no order yet are listed with their own expiry and, for an agent's, the expiry of their fief's scope; an intent that is to be expired is released only once one of the two has passed, read again with the fief held.
rationale: The quote and the agent's other intents may have moved while the intent waited (D-277) or while a process was down, and what can't be read never passes as allowed (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: aac6310b54b45b296f0813845b27baf70096368745b99133b9b511231c36b419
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
  - claim_key: CLAIM-3DB493D24E124606
    claim_text: the intents of every fief that hold a reservation and are no order yet are listed with their own expiry and, for an agent's, the expiry of their fief's scope
    role: descriptive
    status: missing
    span:
      start: 331
      end: 488
    subjects:
      - execution.approval_recheck
  - claim_key: CLAIM-F0E8B7C2F2B012ED
    claim_text: an intent that is to be expired is released only once one of the two has passed, read again with the fief held
    role: descriptive
    status: missing
    span:
      start: 490
      end: 600
    subjects:
      - execution.approval_recheck
logic_claims:
  - CLAIM-B51834DBF08AA0BB
  - CLAIM-953FF504F332B708
  - CLAIM-2B6AF69A80EA27ED
  - CLAIM-3DB493D24E124606
  - CLAIM-F0E8B7C2F2B012ED
id: REQ-execution-approval-rechecks-rules
type: req
---
An intent is checked by the rules again on what they read when the owner approves it or, in autotrade, when it is routed, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written; one past its own expiry is neither approved nor routed; the intents of every fief that hold a reservation and are no order yet are listed with their own expiry and, for an agent's, the expiry of their fief's scope; an intent that is to be expired is released only once one of the two has passed, read again with the fief held.

## Context

The quote and the agent's other intents may have moved while the intent waited (D-277) or while a process was down, and what can't be read never passes as allowed (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.