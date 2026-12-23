---
title: An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
  - P-85
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T19:30:39.908Z'
semantic_text: An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written.
rationale: The quote and the agent's other intents may have moved while the intent waited (P-85, proposed), and what can't be read never passes as allowed (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d75c3dffd877b5c984a73fb729c26304520439af85347353cb49b5232b2c577d
semantic_inventory:
  - claim_key: CLAIM-FF276601A7DD6413
    claim_text: An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 117
    subjects:
      - execution.approval_recheck
  - claim_key: CLAIM-953FF504F332B708
    claim_text: one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 234
    subjects:
      - execution.approval_recheck
logic_claims:
  - CLAIM-FF276601A7DD6413
  - CLAIM-953FF504F332B708
id: REQ-execution-approval-rechecks-rules
type: req
---
An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting, with nothing written.

## Context

The quote and the agent's other intents may have moved while the intent waited (P-85, proposed), and what can't be read never passes as allowed (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.