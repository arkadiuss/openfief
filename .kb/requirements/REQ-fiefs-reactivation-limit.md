---
title: A suspended fief is reactivated only with a drawdown limit wider than its fall from its highest value, whatever suspended it
status: open
semantic_text: A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it, and, after a suspension at its drawdown limit, wider than the limit that suspended it, whatever it was tightened to since, which the fief keeps while it is suspended, a limit narrowed past its fall included; the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly.
tags:
  - control-plane
  - decision:D-267
  - decision:D-265
  - decision:D-246
  - decision:D-239
  - proposal:P-75
firmness: exploratory
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:31.911Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4be5270243e03c8ff1033086cd1da4ecc873ade8142514c2d615f5c5f19a0b03
semantic_inventory:
  - claim_key: CLAIM-A8FA9FDFDF30EAA5
    claim_text: A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it, and, after a suspension at its drawdown limit, wider than the limit that suspended it, whatever it was tightened to since, which the fief keeps while it is suspended, a limit narrowed past its fall included
    role: exception
    status: missing
    span:
      start: 0
      end: 354
    subjects:
      - fiefs.reactivation_limit
  - claim_key: CLAIM-41B405AA40392CEF
    claim_text: the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly
    role: descriptive
    status: missing
    span:
      start: 356
      end: 516
    subjects:
      - fiefs.reactivation_limit
logic_claims:
  - CLAIM-A8FA9FDFDF30EAA5
  - CLAIM-41B405AA40392CEF
id: REQ-fiefs-reactivation-limit
type: req
---
A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it, and, after a suspension at its drawdown limit, wider than the limit that suspended it, whatever it was tightened to since, which the fief keeps while it is suspended, a limit narrowed past its fall included; the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A fief's highest value is never reset. A fief suspended at its drawdown limit returns to active only with a wider limit, set in the owner's re-approval (D-239), whose screen shows how far below its highest value the fief is.
>
> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself.
>
> A fief's lifecycle:
>
> A mode change and intents already open. The gateway reads the fief's mode when it would route an intent, so an intent doesn't carry the mode it was sent under (D-235). Lowering applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising never upgrades an intent already waiting. The account decides which modes a fief can have: manual only without a trading connection, approve-each and autotrade only with one. When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which of them were placed by hand. On an account without a connection the approval form suggests manual, where it would otherwise suggest approve-each. Lowering a mode and tightening a setting (D-265) are allowed while a fief is suspended, and the owner's re-approval of a suspended fief (D-239) carries its mode and settings as one approval. After a drawdown suspension, the wider limit that D-267 asks for is wider than the limit that suspended the fief, whatever it was tightened to since.

D-267, D-265, D-246, D-239, P-75, docs/DESIGN.md and docs/proposals/control-plane.md.