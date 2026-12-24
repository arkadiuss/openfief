---
title: An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-276
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:13.938Z'
semantic_text: An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind; the same change repeated on its approval changes nothing, and says so when what it decided no longer holds; any other change on it is refused.
rationale: A signature that could be used twice would let an old approval bring back a lease, a mode or a fief the owner has since changed (D-276).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 47368f389112730e13dd780784bd2005e77fff061c0506bcbc933467505d36df
semantic_inventory:
  - claim_key: CLAIM-0B364A42289F561D
    claim_text: An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind
    role: descriptive
    status: missing
    span:
      start: 0
      end: 103
    subjects:
      - fiefs.approval_single_use
  - claim_key: CLAIM-67561EE2195C4FDA
    claim_text: the same change repeated on its approval changes nothing, and says so when what it decided no longer holds
    role: normative
    status: ontology_gap
    span:
      start: 105
      end: 211
    subjects:
      - fiefs.approval_single_use
  - claim_key: CLAIM-394A720F97EA243D
    claim_text: any other change on it is refused
    role: descriptive
    status: missing
    span:
      start: 213
      end: 246
    subjects:
      - fiefs.approval_single_use
logic_claims:
  - CLAIM-0B364A42289F561D
  - CLAIM-67561EE2195C4FDA
  - CLAIM-394A720F97EA243D
id: REQ-fiefs-approval-used-once
type: req
---
An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind; the same change repeated on its approval changes nothing, and says so when what it decided no longer holds; any other change on it is refused.

## Context

A signature that could be used twice would let an old approval bring back a lease, a mode or a fief the owner has since changed (D-276). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24.