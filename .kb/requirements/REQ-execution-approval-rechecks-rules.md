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
  recorded_at: '2026-12-23T18:37:37.340Z'
semantic_text: An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting.
rationale: The quote and the agent's other intents may have moved while the intent waited (P-85, proposed), and what can't be read never passes as allowed (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 081b76dbd9db799589e9d22606131d38791c408be94f8f7a08ac1fae9175af24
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
  - claim_key: CLAIM-12EC8CCFF1D2F0F0
    claim_text: one they deny is released with its reservation, once, and one they cannot check keeps waiting
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 212
    subjects:
      - execution.approval_recheck
logic_claims:
  - CLAIM-FF276601A7DD6413
  - CLAIM-12EC8CCFF1D2F0F0
id: REQ-execution-approval-rechecks-rules
type: req
---
An intent the owner approves is checked by the rules again on what they read then, and the decision is stored with it; one they deny is released with its reservation, once, and one they cannot check keeps waiting.

## Context

The quote and the agent's other intents may have moved while the intent waited (P-85, proposed), and what can't be read never passes as allowed (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.