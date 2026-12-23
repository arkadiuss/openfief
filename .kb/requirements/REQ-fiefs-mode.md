---
title: A fief has one of four modes, approve_each by default, and only a move to a more autonomous mode needs the owner's passkey approval
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - decision:D-244
  - proposal:P-75
semantic_text: Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default; its account decides which it can have, manual only without a trading connection, approve_each and autotrade only with one and draft_only with either, at its approval, at a change of mode and at its reactivation, a kept mode included; a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not; a suspended fief's mode is lowered without an approval and raised only by its reactivation, which may set any mode; a draft_only fief reserves nothing.
semantic_inventory:
  - claim_key: CLAIM-F75C74B67B980080
    claim_text: Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 175
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-10CAF67FC15D61E8
    claim_text: its account decides which it can have, manual only without a trading connection, approve_each and autotrade only with one and draft_only with either, at its approval, at a change of mode and at its reactivation, a kept mode included
    role: descriptive
    status: missing
    span:
      start: 177
      end: 409
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-3755723B546BD372
    claim_text: a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not
    role: descriptive
    status: missing
    span:
      start: 411
      end: 523
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-911506DD691EB519
    claim_text: a suspended fief's mode is lowered without an approval and raised only by its reactivation, which may set any mode
    role: normative
    status: ontology_gap
    span:
      start: 525
      end: 639
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-D54BE8F595953B19
    claim_text: a draft_only fief reserves nothing
    role: descriptive
    status: missing
    span:
      start: 641
      end: 675
    subjects:
      - fiefs.mode
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 640c3a465b2398c152bf1670b1d8bd205f22319763a19afa6580fe841511fd84
logic_claims:
  - CLAIM-F75C74B67B980080
  - CLAIM-10CAF67FC15D61E8
  - CLAIM-3755723B546BD372
  - CLAIM-911506DD691EB519
  - CLAIM-D54BE8F595953B19
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:28.740Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-mode
type: req
---
Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default; its account decides which it can have, manual only without a trading connection, approve_each and autotrade only with one and draft_only with either, at its approval, at a change of mode and at its reactivation, a kept mode included; a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not; a suspended fief's mode is lowered without an approval and raised only by its reactivation, which may set any mode; a draft_only fief reserves nothing.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Every fief has a mode, which the owner sets.
>
> A fief's lifecycle:
>
> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change. A push, e-mail or chat notification carries only a link, never an approve action. Approvals expire. A new fief, a lease change and a move to a more autonomous mode (D-235) always need one, in every mode.
>
> A mode change and intents already open. The gateway reads the fief's mode when it would route an intent, so an intent doesn't carry the mode it was sent under (D-235). Lowering applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising never upgrades an intent already waiting. The account decides which modes a fief can have: manual only without a trading connection, approve-each and autotrade only with one. When an account gains a connection, the move out of manual is refused while any intent still waits, since only the owner knows which of them were placed by hand. Lowering a mode and tightening a setting (D-265) are allowed while a fief is suspended, and the owner's re-approval of a suspended fief (D-239) carries its mode and settings as one approval.

D-235, D-239, D-244, P-75, docs/DESIGN.md and docs/proposals/control-plane.md.