---
title: Given a sell-all, when its orders are priced, then each is the owner's percentage below the latest quote, or the price the owner confirmed for want of one
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:13.547Z'
id: SCEN-fiefs-sale-price
type: scenario
---
Given a quote of 33.33 PLN from the current trading day, when a sale is priced 3% below it, then its limit is exactly 32.3301 PLN with no tick and 32.34 PLN with a tick of 0.01; 0%, 100% and a negative percentage are refused; a holding whose quote is from an earlier day is refused with ErrNoQuote unless the owner confirmed a price, which is then its limit as it is, and a confirmed price beside a usable quote is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.