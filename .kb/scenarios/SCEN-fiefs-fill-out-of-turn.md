---
title: Given a fief whose reservation is released, or that is handed over or closed, when the broker reports a fill, then the fief books it with a breach, or returns it as outside the fief
status: active
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:02:14.023Z'
id: SCEN-fiefs-fill-out-of-turn
type: scenario
---
Given a fief that holds 10 units bought for 1,000 PLN and released its buy's reservation, active, suspended or revoked, when a buy's fill of 2 units for 200 PLN with a 1 PLN fee is reported, then it is booked with past_reservation, the holdings cost 1,200 PLN and the shortfall is 1 PLN; when a sale's fill of 4 units is reported, past its order too, then it is booked with past_order and past_reservation and 6 units are left; the active fief is suspended and the others stay as they are; the same fill again changes nothing. Given a fief handed over or closed, when a buy's or a sale's fill is reported, then it comes back as outside the fief with the caller's breaches and no error, twice alike, and the fief is unchanged; one with no execution ID is refused with ErrInvalidFill. A fill that names no reservation is refused with ErrNoReservation.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.