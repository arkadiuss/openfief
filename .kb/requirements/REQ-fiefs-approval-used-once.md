---
title: An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-276
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:27.827Z'
semantic_text: An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind; the same change repeated on its approval changes nothing, and any other change on it is refused.
rationale: A signature that could be used twice would let an old approval bring back a lease, a mode or a fief the owner has since changed (D-276).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8b79d56eebe15549bcc35abc472f4e16832a7da31747e1b92a64e69c7f154ec3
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
  - claim_key: CLAIM-B8FC907F886EE30C
    claim_text: the same change repeated on its approval changes nothing, and any other change on it is refused
    role: descriptive
    status: missing
    span:
      start: 105
      end: 200
    subjects:
      - fiefs.approval_single_use
logic_claims:
  - CLAIM-0B364A42289F561D
  - CLAIM-B8FC907F886EE30C
id: REQ-fiefs-approval-used-once
type: req
---
An approval of a decision on a fief, of clearing a kill or of routing an intent is stored once per kind; the same change repeated on its approval changes nothing, and any other change on it is refused.

## Context

A signature that could be used twice would let an old approval bring back a lease, a mode or a fief the owner has since changed (D-276). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.