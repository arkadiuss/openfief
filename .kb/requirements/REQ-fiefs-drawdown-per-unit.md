---
title: A fief's scaled peak is rounded up at 12 decimal places, both values at the same prices, so rounding never suspends a fief later
status: open
semantic_text: When money moves in or out of a fief, its peak is multiplied by the value after and divided by the value before, both at the same prices, and rounded up at 12 decimal places, so the fall in percent stays the same but for the rounding, which never suspends a fief later.
tags:
  - control-plane
  - decision:D-272
  - decision:D-246
  - decision:D-267
firmness: exploratory
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:26.432Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2b699caf7fdfaf7aabdff1415e621a6c1418c30c6bd789231d8bbe685ce65a30
semantic_inventory:
  - claim_key: CLAIM-D1D62D7FF893F057
    claim_text: When money moves in or out of a fief, its peak is multiplied by the value after and divided by the value before, both at the same prices, and rounded up at 12 decimal places, so the fall in percent stays the same but for the rounding, which never suspends a fief later
    role: condition
    status: missing
    span:
      start: 0
      end: 268
    subjects:
      - fiefs.drawdown_flow
logic_claims:
  - CLAIM-D1D62D7FF893F057
id: REQ-fiefs-drawdown-per-unit
type: req
---
When money moves in or out of a fief, its peak is multiplied by the value after and divided by the value before, both at the same prices, and rounded up at 12 decimal places, so the fall in percent stays the same but for the rounding, which never suspends a fief later.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The fall of D-246 is measured per unit, as a fund's is, so that moving money doesn't change it: when gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value. A sweep is then not a fall, and a top-up is not a new high and can't lift a suspension. A fief whose value is zero takes no money, and a fief's whole value can't be taken out: closing is how it gives everything back.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).
>
> A fief's highest value is never reset. A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval (D-239), whose screen shows that fall.

D-272, D-246, D-267, docs/DESIGN.md and docs/proposals/control-plane.md.