---
title: A fief's four modes are ordered by the agent's autonomy, the owner always names it, and the account's modes hold at approval, at a change of mode and at reactivation
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - decision:D-244
  - decision:D-269
  - decision:D-270
semantic_text: A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, and the owner names the mode at approval, which is refused without one and never defaulted; what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included; a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows; a draft_only fief reserves nothing.
semantic_inventory:
  - claim_key: CLAIM-8C9954013C0EB664
    claim_text: A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, and the owner names the mode at approval, which is refused without one and never defaulted
    role: descriptive
    status: missing
    span:
      start: 0
      end: 190
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-0FC1242E76A3E76C
    claim_text: what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included
    role: descriptive
    status: missing
    span:
      start: 192
      end: 309
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-BF44743294E66412
    claim_text: a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows
    role: normative
    status: missing
    span:
      start: 311
      end: 412
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-D54BE8F595953B19
    claim_text: a draft_only fief reserves nothing
    role: descriptive
    status: missing
    span:
      start: 414
      end: 448
    subjects:
      - fiefs.mode
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1b98af8709f574a9658a5dbe3d5a09baa13ed626b684ebbe6f02504748359b86
logic_claims:
  - CLAIM-8C9954013C0EB664
  - CLAIM-0FC1242E76A3E76C
  - CLAIM-BF44743294E66412
  - CLAIM-D54BE8F595953B19
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:28.740Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-mode
type: req
---
A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, and the owner names the mode at approval, which is refused without one and never defaulted; what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included; a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows; a draft_only fief reserves nothing.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Every fief has a mode, which the owner sets.
>
> A fief's lifecycle:
>
> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change. A push, e-mail or chat notification carries only a link, never an approve action. Approvals expire. A new fief, a lease change and a move to a more autonomous mode (D-235) always need one, in every mode.
>
> The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either. When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.
>
> While a fief is suspended, the owner can still lower its mode and tighten a setting (D-265). The owner's re-approval of a suspended fief (D-239) is one approval (D-244) that carries the fief's mode and settings.

D-235, D-239, D-244, D-269, D-270, docs/DESIGN.md and docs/proposals/control-plane.md.