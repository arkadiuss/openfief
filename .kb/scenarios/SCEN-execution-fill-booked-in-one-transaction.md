---
title: Given a working order, when its fill and its cancel are reported several times at once, then the fill is booked once and the rest is released
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T18:21:00.656Z'
id: SCEN-execution-fill-booked-in-one-transaction
type: scenario
---
Given a working order of 10 units, when a fill of 4 is reported five times and a cancel confirming 4 filled twice, all at once, then the fill is booked once, the fief stays active, and once settled only the cost of 4 units, their share of the exit-fee reserve and the fill's fee as a shortfall are left; an execution ID of another order of its account, of the same fief or another, changes nothing. Given a fill that comes before the broker's acceptance, after its rejection, after the final fill, a cancel, a kill or the settlement, or to a revoked fief, when it is reported twice, then it is booked once to its order and its fief; to a fief handed over or closed, or for an intent never routed, it is kept apart once with that reason. Given one execution ID on two accounts, when both fills are reported, then both are booked. Given an order cancelled with nothing filled, when it is settled, then its intent is released, the order stays cancelled and the reservation is released once; when a late fill then comes, it is booked with its breaches and the order can be settled. Given damaged rows of the fief, its reservation, the intent, its decision, the order or its fills, when two fills are reported twice each, then each is kept once and nothing else changes; when the rows are repaired and the kept fills booked, while reports are repeated, then each is booked once, the oldest first; one the database can't store fails. Given a fill reported on another account than the fief's, for an unknown intent or none, or for an order that has no account or broker ID, isn't the intent's, or has another quantity or currency, when it is reported twice, or eight times at once, then it is kept once with that reason and one event and the books don't change, and the right report of it is still booked; and a report with no ID, units, price or time fails and leaves nothing.

Amounts and instruments are synthetic.