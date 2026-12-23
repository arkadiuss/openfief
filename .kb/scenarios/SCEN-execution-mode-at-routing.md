---
title: Given an intent not yet routed, when its fief's mode changes, then a lowered mode takes effect on it at once and a raise leaves it
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:12.022Z'
id: SCEN-execution-mode-at-routing
type: scenario
---
Given a fief in any of the four modes with one intent submitted, reserved, awaiting the owner or routed, when its mode is changed to each of the four, then a move down to approve_each or manual sends a reserved intent to the owner, a move down to draft_only releases a reserved or awaiting one with its reservation, and a submitted or routed intent, and every intent under a raise or no change, stays; the intent is then routed only by the step the fief's mode now allows, and by none while the fief is suspended. A reserved intent kept from autotrade is refused under a lower mode, with another fief or none; a move out of manual is refused with ErrIntentWaits while the agent's or a sell-all's intent awaits the owner, and allowed once it is placed by hand; a lowering or a move out of manual that leaves out the intent of an open reservation is refused with ErrIntentMissing and changes nothing.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.