---
title: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken, whatever state its fiefs are still in
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-245
  - decision:D-248
  - decision:D-271
  - decision:D-275
  - decision:D-276
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:26.330Z'
semantic_text: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken, whatever state its fiefs are still in; a change that gives a fief authority at the same moment as a kill is refused or found by it; only the owner's approval clears a kill, and only the kill the owner saw and those before it, once no fief in its scope is active or approved; clearing a kill activates no fief and leaves a later kill of the same scope and every kill of another scope standing.
rationale: A kill is a state, not a moment (D-275), so an approval already under way can't undo it (D-245), nor can a clear signed before a second kill (D-276).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9ad88d4bd8d69f2c09633815e18fe19587709da438e3a6868589692f135e341d
semantic_inventory:
  - claim_key: CLAIM-02C2C8B2DD7A4D76
    claim_text: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken, whatever state its fiefs are still in
    role: descriptive
    status: missing
    span:
      start: 0
      end: 240
    subjects:
      - fiefs.standing_kill
  - claim_key: CLAIM-59081D77980CAE9C
    claim_text: a change that gives a fief authority at the same moment as a kill is refused or found by it
    role: descriptive
    status: missing
    span:
      start: 242
      end: 333
    subjects:
      - fiefs.standing_kill
  - claim_key: CLAIM-29697C05F09FE626
    claim_text: only the owner's approval clears a kill, and only the kill the owner saw and those before it, once no fief in its scope is active or approved
    role: normative
    status: ontology_gap
    span:
      start: 335
      end: 476
    subjects:
      - fiefs.standing_kill
  - claim_key: CLAIM-D78DD674C8469C25
    claim_text: clearing a kill activates no fief and leaves a later kill of the same scope and every kill of another scope standing
    role: descriptive
    status: missing
    span:
      start: 478
      end: 594
    subjects:
      - fiefs.standing_kill
logic_claims:
  - CLAIM-02C2C8B2DD7A4D76
  - CLAIM-59081D77980CAE9C
  - CLAIM-29697C05F09FE626
  - CLAIM-D78DD674C8469C25
id: REQ-fiefs-global-kill-stands
type: req
---
While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken, whatever state its fiefs are still in; a change that gives a fief authority at the same moment as a kill is refused or found by it; only the owner's approval clears a kill, and only the kill the owner saw and those before it, once no fief in its scope is active or approved; clearing a kill activates no fief and leaves a later kill of the same scope and every kill of another scope standing.

## Context

A kill is a state, not a moment (D-275), so an approval already under way can't undo it (D-245), nor can a clear signed before a second kill (D-276). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.