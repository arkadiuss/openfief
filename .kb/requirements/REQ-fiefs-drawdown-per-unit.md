---
title: A fief's fall is measured per unit, so money moving in or out scales its peak by the same factor as its value
status: open
semantic_text: 'A fief''s fall from its highest value is measured per unit: when money moves in or out, by a sweep of gains, a top-up or a lease change, the peak is multiplied by the value after and divided by the value before, both at the same prices and rounded up at 12 decimal places, so the fall in percent stays the same and rounding never suspends a fief later; a top-up is no new high and lifts no fief out of a suspension; a fief whose value is zero takes no money.'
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
semantic_source_hash: 0d3b96ead5f17cea285ccb93238e37444decc0347fe6f36fb594f3e09fd19392
semantic_inventory:
  - claim_key: CLAIM-60486550CD8616C4
    claim_text: 'A fief''s fall from its highest value is measured per unit: when money moves in or out, by a sweep of gains, a top-up or a lease change, the peak is multiplied by the value after and divided by the value before, both at the same prices and rounded up at 12 decimal places, so the fall in percent stays the same and rounding never suspends a fief later'
    role: normative
    status: missing
    span:
      start: 0
      end: 350
    subjects:
      - fiefs.drawdown_flow
  - claim_key: CLAIM-0A76380344ADC03D
    claim_text: a top-up is no new high and lifts no fief out of a suspension
    role: descriptive
    status: missing
    span:
      start: 352
      end: 413
    subjects:
      - fiefs.drawdown_flow
  - claim_key: CLAIM-32E18340F4144B1C
    claim_text: a fief whose value is zero takes no money
    role: descriptive
    status: missing
    span:
      start: 415
      end: 456
    subjects:
      - fiefs.drawdown_flow
logic_claims:
  - CLAIM-60486550CD8616C4
  - CLAIM-0A76380344ADC03D
  - CLAIM-32E18340F4144B1C
id: REQ-fiefs-drawdown-per-unit
type: req
---
A fief's fall from its highest value is measured per unit: when money moves in or out, by a sweep of gains, a top-up or a lease change, the peak is multiplied by the value after and divided by the value before, both at the same prices and rounded up at 12 decimal places, so the fall in percent stays the same and rounding never suspends a fief later; a top-up is no new high and lifts no fief out of a suspension; a fief whose value is zero takes no money.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The fall of D-246 is measured per unit, as a fund's is, so that moving money doesn't change it: when gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value. A sweep is then not a fall, and a top-up is not a new high and can't lift a suspension. A fief whose value is zero takes no money, and a fief's whole value can't be taken out: closing is how it gives everything back.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).
>
> A fief's highest value is never reset. A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval (D-239), whose screen shows that fall.

D-272, D-246, D-267, docs/DESIGN.md and docs/proposals/control-plane.md.