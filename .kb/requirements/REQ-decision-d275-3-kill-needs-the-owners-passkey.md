---
title: 'A kill needs the owner''s passkey: a signature bound to exactly what is killed, used once and kept with the kill.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-275#3
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: 'A kill needs the owner''s passkey: a signature bound to exactly what is killed, used once and kept with the kill.'
origin:
  kind: import
  ref: design-decisions:D-275#3
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-07C55CEB8DE4EF86
    claim_text: 'A kill needs the owner''s passkey: a signature bound to exactly what is killed, used once and kept with the kill'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 111
    subjects:
      - fiefs.kill_needs_the_owners_passkey
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b259d34160084342ec4817030f601fcc5498bc9e028776def113e3abc6dd588a
logic_claims:
  - CLAIM-07C55CEB8DE4EF86
id: REQ-decision-d275-3-kill-needs-the-owners-passkey
type: req
---
A kill needs the owner's passkey: a signature bound to exactly what is killed, used once and kept with the kill.

## Context

A stolen session can't stop everything, and who killed what can be verified later. When the database takes no record, the kill still cancels what it can, and is then not kept.

## Source

> A kill needs the owner's passkey: a signature bound to exactly what is killed, used once and kept with the kill.

docs/DESIGN.md, D-275.