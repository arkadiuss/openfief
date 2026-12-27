---
title: Only the owner, named by their session, revokes or closes a fief, and closing takes no passkey signature
status: open
semantic_text: A fief is revoked and closed only by the owner, named by the ID of the session they act in, which the step's audit entry carries; either is refused without them, closing one needs no passkey signature and revoking one does, and an owner is made only from an ID shaped as a session's.
tags:
  - control-plane
  - decision:D-239
  - decision:D-250
  - decision:D-244
firmness: exploratory
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-27T08:54:32.471Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: af580464a9b92d25fc6209d442ebbb724c939951d5b534565fb837f83406a317
semantic_inventory:
  - claim_key: CLAIM-07183CA0FF4DBFF2
    claim_text: A fief is revoked and closed only by the owner, named by the ID of the session they act in, which the step's audit entry carries
    role: descriptive
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - fiefs.ending_actor
  - claim_key: CLAIM-63E5E0DB89B38961
    claim_text: either is refused without them, closing one needs no passkey signature and revoking one does, and an owner is made only from an ID shaped as a session's
    role: descriptive
    status: missing
    span:
      start: 130
      end: 282
    subjects:
      - fiefs.ending_actor
logic_claims:
  - CLAIM-07183CA0FF4DBFF2
  - CLAIM-63E5E0DB89B38961
id: REQ-fiefs-ended-by-the-owner
type: req
---
A fief is revoked and closed only by the owner, named by the ID of the session they act in, which the step's audit entry carries; either is refused without them, closing one needs no passkey signature and revoking one does, and an owner is made only from an ID shaped as a session's.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A fief's lifecycle:
>
> Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name. Each audit entry carries the hash of the entry before it, and a command verifies the chain.
>
> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change. A push, e-mail or chat notification carries only a link, never an approve action. Approvals expire. A new fief, a lease change and a move to a more autonomous mode (D-235) always need one, in every mode.

D-239, D-250, D-244, docs/DESIGN.md and docs/proposals/control-plane.md.