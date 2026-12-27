---
title: The unsent orders of an earlier install are refused
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-307
semantic_text: An agent's order that no broker has yet and that the owner didn't place by hand must end by the rule agent.replaced and release its reservation once the install that sent it is gone or isn't the one the fief is leased to; while that can't be told the order must neither be sent nor end; the owner's own sale is never asked.
rationale: 'A reinstalled agent is another agent (D-307), and the owner may have leased the fief to the new one before the old order''s turn comes. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:31:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-48F03C20024FB1E1
    claim_text: An agent's order that no broker has yet and that the owner didn't place by hand must end by the rule agent.replaced and release its reservation once the install that sent it is gone or isn't the one the fief is leased to
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 220
    subjects:
      - execution.vanished_sender
  - claim_key: CLAIM-5EF7579B7EE3E76D
    claim_text: while that can't be told the order must neither be sent nor end
    role: normative
    status: missing
    span:
      start: 222
      end: 285
    subjects:
      - execution.vanished_sender
  - claim_key: CLAIM-085FC36F0B568B69
    claim_text: the owner's own sale is never asked
    role: descriptive
    status: missing
    span:
      start: 287
      end: 322
    subjects:
      - execution.vanished_sender
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5d35066a24e7b5702637eea61ddea927faf9aa676efe10fa7243574ba59d2d06
logic_claims:
  - CLAIM-48F03C20024FB1E1
  - CLAIM-5EF7579B7EE3E76D
  - CLAIM-085FC36F0B568B69
id: REQ-execution-orders-of-lost-install
type: req
---
An agent's order that no broker has yet and that the owner didn't place by hand must end by the rule agent.replaced and release its reservation once the install that sent it is gone or isn't the one the fief is leased to; while that can't be told the order must neither be sent nor end; the owner's own sale is never asked.

## Context

A reinstalled agent is another agent (D-307), and the owner may have leased the fief to the new one before the old order's turn comes. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.