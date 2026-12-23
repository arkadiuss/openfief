---
title: A fief moves only along D-239's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: A fief moves only along the edges of D-239's lifecycle diagram, with a suspended fief's lowered mode and tightened settings beside them, and every other transition is refused with a typed transition error; an active fief's changed lease, mode or setting keeps it active, unless a narrowed drawdown limit suspends it, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch; only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.
tags:
  - control-plane
  - decision:D-239
  - decision:D-245
  - decision:D-265
  - proposal:P-75
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:44.053Z'
semantic_inventory:
  - claim_key: CLAIM-95FB01BF9DE7FDF1
    claim_text: A fief moves only along the edges of D-239's lifecycle diagram, with a suspended fief's lowered mode and tightened settings beside them, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 204
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-76FB3AFB3617913D
    claim_text: an active fief's changed lease, mode or setting keeps it active, unless a narrowed drawdown limit suspends it, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch
    role: exception
    status: ontology_gap
    span:
      start: 206
      end: 422
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-FFD8587C469A1B43
    claim_text: only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it
    role: normative
    status: ontology_gap
    span:
      start: 424
      end: 729
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-EAE7DF28283D83B1
    claim_text: the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt
    role: descriptive
    status: missing
    span:
      start: 731
      end: 904
    subjects:
      - fiefs.lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d770f8a42a53d693cb6d53b55a6b1c627d8bb16d2ef70906983c2df29975355d
logic_claims:
  - CLAIM-95FB01BF9DE7FDF1
  - CLAIM-76FB3AFB3617913D
  - CLAIM-FFD8587C469A1B43
  - CLAIM-EAE7DF28283D83B1
id: REQ-fiefs-lifecycle
type: req
rationale: Reason not stated beyond the decisions' own text
---
A fief moves only along the edges of D-239's lifecycle diagram, with a suspended fief's lowered mode and tightened settings beside them, and every other transition is refused with a typed transition error; an active fief's changed lease, mode or setting keeps it active, unless a narrowed drawdown limit suspends it, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch; only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A fief's lifecycle:
>
> A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.
>
> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once.
>
> A mode change and intents already open. The gateway reads the fief's mode when it would route an intent, so an intent doesn't carry the mode it was sent under (D-235). Lowering applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising never upgrades an intent already waiting. The account decides which modes a fief can have: manual only without a trading connection, approve-each and autotrade only with one. When an account gains a connection, the move out of manual is refused while any intent still waits, since only the owner knows which of them were placed by hand. Lowering a mode and tightening a setting (D-265) are allowed while a fief is suspended, and the owner's re-approval of a suspended fief (D-239) carries its mode and settings as one approval.

D-239, D-245, D-265, P-75, docs/DESIGN.md and docs/proposals/control-plane.md.