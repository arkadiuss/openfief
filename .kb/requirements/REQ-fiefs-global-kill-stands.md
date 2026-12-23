---
title: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-245
  - decision:D-248
  - decision:D-271
  - P-86
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T17:22:14.770Z'
semantic_text: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken; a change that gives a fief authority at the same moment as a kill is refused or found by it; only the owner's approval clears a kill, once no fief in its scope is active, and clearing it activates no fief and leaves every other kill standing.
rationale: A kill is a state, not a moment (P-86, proposed), so an approval already under way can't undo it (D-245).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dbb4d483129db51d2d5c1586a7e2b92440545ddcc983dc594351c99a465bc56b
semantic_inventory:
  - claim_key: CLAIM-4061DD3A532DBA19
    claim_text: While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken
    role: descriptive
    status: missing
    span:
      start: 0
      end: 201
    subjects:
      - fiefs.standing_kill
  - claim_key: CLAIM-59081D77980CAE9C
    claim_text: a change that gives a fief authority at the same moment as a kill is refused or found by it
    role: descriptive
    status: missing
    span:
      start: 203
      end: 294
    subjects:
      - fiefs.standing_kill
  - claim_key: CLAIM-419A699647566003
    claim_text: only the owner's approval clears a kill, once no fief in its scope is active, and clearing it activates no fief and leaves every other kill standing
    role: descriptive
    status: missing
    span:
      start: 296
      end: 444
    subjects:
      - fiefs.standing_kill
logic_claims:
  - CLAIM-4061DD3A532DBA19
  - CLAIM-59081D77980CAE9C
  - CLAIM-419A699647566003
id: REQ-fiefs-global-kill-stands
type: req
---
While a kill of an agent, a sleeve or everything stands, no fief in its scope is approved, activated or reapproved, no intent of one is reserved, no agent's intent is routed and no agent in it is woken; a change that gives a fief authority at the same moment as a kill is refused or found by it; only the owner's approval clears a kill, once no fief in its scope is active, and clearing it activates no fief and leaves every other kill standing.

## Context

A kill is a state, not a moment (P-86, proposed), so an approval already under way can't undo it (D-245). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.