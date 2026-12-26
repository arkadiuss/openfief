---
title: A part of an order is booked and the rest waits on
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:44:23.420Z'
id: SCEN-execution-hand-part
type: scenario
---
Given an order of ten units marked as placed, or an intent for ten that waits for the owner
When the import brings a purchase of four
Then nothing is filled and the owner is asked
When they say that it is of the order
Then it is a partial fill, and the reservation for the other six stays
When the import goes past the fifth day
Then the owner is told that the rest has no transaction
When it brings purchases of two and of four on one day
Then they fill the rest.