---
title: Given a manual fief's intents, when the owner places, confirms, denies or leaves them, then the import's transactions are their fills or the owner's own
status: active
origin:
  kind: agent
  ref: D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts
  recorded_at: '2026-12-30T17:16:33.714Z'
id: SCEN-execution-manual-mode
type: scenario
---
Given a manual fief with a 5,000 PLN lease and an intent to buy 10 units, when it is taken, then it awaits the owner; marked as placed, it is routed and keeps its reservation; and the import's purchase of 10 units at 99 PLN with a fee of 1 PLN is its fill, once however often it is imported. A purchase imported before the marking is held: when the owner says that it is the intent's, it is the fill, and when they say no, it stays their own trade and the intent waits on. An intent nobody placed ends as the next session opens and frees what it reserved. A sale placed by hand is filled by the import's sale. The fief is active throughout, and at the end holds and reserves nothing. In draft_only no intent is submitted, and in approve_each and autotrade none is marked as placed by hand.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.