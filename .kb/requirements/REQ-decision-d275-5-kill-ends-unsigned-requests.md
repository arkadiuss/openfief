---
title: A kill ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-275#5
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A kill ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting.
origin:
  kind: import
  ref: design-decisions:D-275#5
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-3E320270416F94E4
    claim_text: A kill ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting
    role: descriptive
    status: missing
    span:
      start: 0
      end: 138
    subjects:
      - fiefs.kill_ends_unsigned_requests
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9d462716d9268f4c0d6a7c7d8056863997f255d697e763941cbc7fca32e252ca
logic_claims:
  - CLAIM-3E320270416F94E4
id: REQ-decision-d275-5-kill-ends-unsigned-requests
type: req
---
A kill ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting.

## Context

What was asked before the kill rests on what the owner knew before it. A request to clear a kill stays.

## Source

> A kill also ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting (D-276): whoever wanted the change asks again once the kill is cleared.

docs/DESIGN.md, D-275.