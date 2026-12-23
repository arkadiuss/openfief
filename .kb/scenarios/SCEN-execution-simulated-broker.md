---
title: Given a simulated broker with 10,000 PLN and made-up instruments, when orders are placed, filled and cancelled, then cash and units follow
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:42.144Z'
id: SCEN-execution-simulated-broker
type: scenario
---
Given a simulated broker with 10,000 PLN, a 2 PLN fee per order and two made-up instruments, when limit orders are placed, filled in parts at scripted prices, cancelled, and a manual trade is booked with no order, then orders for unknown instruments, without a limit price, above the free cash or units, or scripted to fail are rejected, fills happen only at prices that reach the limit, cancelled orders release what they held, and the cash and units match every fill and manual trade.

Everything is synthetic and in-process: no network and no wall clock.