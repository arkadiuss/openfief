---
title: A kill sells nothing; the owner's separately confirmed sell-all reserves a complete exit of each holding of a suspended or revoked fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-246
  - decision:D-241
  - decision:D-266
  - decision:D-271
semantic_text: A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each priced holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without; a holding with no price holds back none of the others and is returned with its units, nothing reserved, for the owner to price; what its orders left unsold is reported for the owner to price again.
semantic_inventory:
  - claim_key: CLAIM-A8544C8A2D981FC5
    claim_text: A kill sells nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 20
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-845FE8C4A8F93EBB
    claim_text: the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each priced holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else
    role: descriptive
    status: missing
    span:
      start: 22
      end: 374
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-D1936DDA33E71137
    claim_text: it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without
    role: descriptive
    status: missing
    span:
      start: 376
      end: 622
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-7EDAE154BF552258
    claim_text: a holding with no price holds back none of the others and is returned with its units, nothing reserved, for the owner to price
    role: descriptive
    status: missing
    span:
      start: 624
      end: 750
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-838563AC2CF63A28
    claim_text: what its orders left unsold is reported for the owner to price again
    role: descriptive
    status: missing
    span:
      start: 752
      end: 820
    subjects:
      - fiefs.sell_all
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e198266713bd9b369dbc2b07df2626ccf9c272d7591acc129f8bc891a7e08a33
logic_claims:
  - CLAIM-A8544C8A2D981FC5
  - CLAIM-845FE8C4A8F93EBB
  - CLAIM-D1936DDA33E71137
  - CLAIM-7EDAE154BF552258
  - CLAIM-838563AC2CF63A28
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:36.340Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-sell-all
type: req
---
A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each priced holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without; a holding with no price holds back none of the others and is returned with its units, nothing reserved, for the owner to price; what its orders left unsold is reported for the owner to price again.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).
>
> The budget ledger lives in PostgreSQL (D-55): a reservation is one conditional update in the same transaction as its intent's row, and control-plane events leave through the core's outbox. The ledger reserves an intent's notional and fee as soon as the rules allow it, before any approval, and releases it on denial, expiry, cancellation or kill, so the owner only ever approves a trade already funded within the lease. A buy also reserves the fee of selling what it buys, held while the fief holds those units, so a fief at its full lease can still exit each holding in one order. A sell reserves the units it sells, and its fee only as far as it exceeds that held fee, never offset by the proceeds it expects.
>
> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.
>
> That sale is the owner's own action, not an agent's intent, so the fief's mode doesn't limit it. The owner confirms it with a passkey check. On an account with a trading connection its orders are then routed; on an account without one they are shown for the owner to place by hand and matched when the import arrives. A holding with no price doesn't hold back the rest: the others are sold, and that one is shown for the owner to price.

D-245, D-246, D-241, D-266, D-271, docs/DESIGN.md and docs/proposals/control-plane.md.