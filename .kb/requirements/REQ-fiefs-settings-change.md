---
title: A change of a fief's settings that loosens any is a loosening, a suspended fief is only tightened, and a ceiling is at least the lease
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-265
  - decision:D-237
  - decision:D-246
  - proposal:P-75
  - proposal:P-81
semantic_text: A change of a fief's settings that loosens any of them is a loosening whatever it tightens besides; a drawdown limit narrowed to exactly the fief's fall suspends it as one narrowed past it does; a suspended fief's settings are only tightened that way and leave it suspended, and are loosened only by its reactivation, whose one approval carries its mode and settings; a ceiling below the lease as it is now, compounded gains included, is refused, and a move from compound to sweep leaves the lease as it is.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:23.518Z'
semantic_inventory:
  - claim_key: CLAIM-8820134B42C3011A
    claim_text: A change of a fief's settings that loosens any of them is a loosening whatever it tightens besides
    role: descriptive
    status: missing
    span:
      start: 0
      end: 98
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-C0AF1D298EA12FFF
    claim_text: a drawdown limit narrowed to exactly the fief's fall suspends it as one narrowed past it does
    role: descriptive
    status: missing
    span:
      start: 100
      end: 193
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-012074EEE855634D
    claim_text: a suspended fief's settings are only tightened that way and leave it suspended, and are loosened only by its reactivation, whose one approval carries its mode and settings
    role: descriptive
    status: missing
    span:
      start: 195
      end: 366
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-5B01353D1CB49F5B
    claim_text: a ceiling below the lease as it is now, compounded gains included, is refused, and a move from compound to sweep leaves the lease as it is
    role: descriptive
    status: missing
    span:
      start: 368
      end: 506
    subjects:
      - fiefs.settings_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 38511c30cd1edad5ae334070010c46016bf5cc5f33c46d529c4de88e91490d4e
logic_claims:
  - CLAIM-8820134B42C3011A
  - CLAIM-C0AF1D298EA12FFF
  - CLAIM-012074EEE855634D
  - CLAIM-5B01353D1CB49F5B
id: REQ-fiefs-settings-change
type: req
---
A change of a fief's settings that loosens any of them is a loosening whatever it tightens besides; a drawdown limit narrowed to exactly the fief's fall suspends it as one narrowed past it does; a suspended fief's settings are only tightened that way and leave it suspended, and are loosened only by its reactivation, whose one approval carries its mode and settings; a ceiling below the lease as it is now, compounded gains included, is refused, and a move from compound to sweep leaves the lease as it is.

## Context

Reason not stated beyond the texts quoted below.

## Source

> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once.
>
> Each fief has a gains setting. Sweep, the default: a sale's proceeds return to the fief up to its lease, and the rest goes back to the offensive sleeve. Compound: realized gains raise the lease up to a ceiling the owner sets when approving the fief, and above the ceiling they are swept. Losses and fees form one shortfall below the lease, which proceeds fill before anything is swept; an approved top-up fills it without raising the lease.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself.
>
> A mode change and intents already open. The gateway reads the fief's mode when it would route an intent, so an intent doesn't carry the mode it was sent under (D-235). Lowering applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising never upgrades an intent already waiting. The account decides which modes a fief can have: manual only without a trading connection, approve-each and autotrade only with one. When an account gains a connection, the move out of manual is refused while any intent still waits, since only the owner knows which of them were placed by hand. Lowering a mode and tightening a setting (D-265) are allowed while a fief is suspended, and the owner's re-approval of a suspended fief (D-239) carries its mode and settings as one approval.
>
> The ceiling and the lease. A ceiling can't be set below the fief's current lease, which includes gains already compounded into it. A move from compound to sweep keeps the lease where it is; shrinking it is a lease change.

D-265, D-237, D-246, P-75, P-81, docs/DESIGN.md and docs/proposals/control-plane.md.