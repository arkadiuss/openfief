---
title: A suspended fief is reactivated only with a drawdown limit wider than its fall from its highest value, whatever suspended it
status: open
semantic_text: A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it; the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly.
tags:
  - control-plane
  - decision:D-267
  - decision:D-246
  - decision:D-239
firmness: exploratory
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:31.911Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 26d259981e5b3192d87c7ffd293aeb7f12eddeea9cfa3076c9e0f687056b21f9
semantic_inventory:
  - claim_key: CLAIM-5FDA58752F5891C3
    claim_text: A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it
    role: exception
    status: missing
    span:
      start: 0
      end: 146
    subjects:
      - fiefs.reactivation_limit
  - claim_key: CLAIM-41B405AA40392CEF
    claim_text: the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly
    role: descriptive
    status: missing
    span:
      start: 148
      end: 308
    subjects:
      - fiefs.reactivation_limit
logic_claims:
  - CLAIM-5FDA58752F5891C3
  - CLAIM-41B405AA40392CEF
id: REQ-fiefs-reactivation-limit
type: req
---
A suspended fief's reactivation is refused unless its drawdown limit is then wider than its fall from its highest value now, whatever suspended it; the current fall in percent is computed from the highest value and the value the caller gives, rounded up at 8 decimal places for the owner and compared exactly.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A fief's highest value is never reset. A fief suspended at its drawdown limit returns to active only with a wider limit, set in the owner's re-approval (D-239), whose screen shows how far below its highest value the fief is.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself.
>
> A fief's lifecycle:

D-267, D-246, D-239, docs/DESIGN.md and docs/proposals/control-plane.md.