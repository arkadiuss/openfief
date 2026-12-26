---
title: The core makes an approved fief active only for the agent it was approved for
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-212
  - decision:D-239
  - decision:D-261
semantic_text: The core makes each approved fief active while agents may run, and closes one that wasn't active within seven days of its approval; a fief whose agent's plugin isn't the install the approval names never becomes active, and the owner is told of each approved or active fief without its agent, and of each that didn't start in 15 minutes or was closed for it; no agent is woken for a fief that SpiceDB doesn't let it act on.
rationale: 'An agent''s name says nothing of what runs under it: another plugin installed under the name would get the money the owner approved for the first. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T07:35:26.000Z'
semantic_inventory:
  - claim_key: CLAIM-D923346DD21EF59F
    claim_text: The core makes each approved fief active while agents may run, and closes one that wasn't active within seven days of its approval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 130
    subjects:
      - core.fief_activation
  - claim_key: CLAIM-2D2FA4BC4BC3E210
    claim_text: a fief whose agent's plugin isn't the install the approval names never becomes active, and the owner is told of each approved or active fief without its agent, and of each that didn't start in 15 minutes or was closed for it
    role: descriptive
    status: missing
    span:
      start: 132
      end: 356
    subjects:
      - core.fief_activation
  - claim_key: CLAIM-66BE33BAEC99C29B
    claim_text: no agent is woken for a fief that SpiceDB doesn't let it act on
    role: descriptive
    status: missing
    span:
      start: 358
      end: 421
    subjects:
      - core.fief_activation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 96fe49668b870bb38420d48cfa4be81272835b7b5e63640ad900cb40e39c8b02
logic_claims:
  - CLAIM-D923346DD21EF59F
  - CLAIM-2D2FA4BC4BC3E210
  - CLAIM-66BE33BAEC99C29B
id: REQ-core-fief-activation
type: req
---
The core makes each approved fief active while agents may run, and closes one that wasn't active within seven days of its approval; a fief whose agent's plugin isn't the install the approval names never becomes active, and the owner is told of each approved or active fief without its agent, and of each that didn't start in 15 minutes or was closed for it; no agent is woken for a fief that SpiceDB doesn't let it act on.

## Context

An agent's name says nothing of what runs under it: another plugin installed under the name would get the money the owner approved for the first. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26.