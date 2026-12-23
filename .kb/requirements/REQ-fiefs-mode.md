---
title: A fief's four modes are ordered by the agent's autonomy, approve_each is the default, and the account's modes hold at approval, at a change of mode and at reactivation
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - decision:D-244
  - decision:D-269
  - decision:D-270
semantic_text: A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, with approve_each the default at approval; what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included; a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows; a draft_only fief reserves nothing.
semantic_inventory:
  - claim_key: CLAIM-AFDEF1DBA4C852B5
    claim_text: A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, with approve_each the default at approval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-0FC1242E76A3E76C
    claim_text: what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included
    role: descriptive
    status: missing
    span:
      start: 143
      end: 260
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-BF44743294E66412
    claim_text: a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows
    role: normative
    status: missing
    span:
      start: 262
      end: 363
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-D54BE8F595953B19
    claim_text: a draft_only fief reserves nothing
    role: descriptive
    status: missing
    span:
      start: 365
      end: 399
    subjects:
      - fiefs.mode
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 427dd5d3a62dcf4c26100529b03695fab9a8f98b1d25102ccdfb7a5fe0293758
logic_claims:
  - CLAIM-AFDEF1DBA4C852B5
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
A fief's modes are draft_only, manual, approve_each and autotrade in order of the agent's autonomy, with approve_each the default at approval; what its account allows is checked at its approval, at a change of mode and at its reactivation, a kept mode included; a suspended fief's mode is raised only by its reactivation, which may set any mode the account allows; a draft_only fief reserves nothing.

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