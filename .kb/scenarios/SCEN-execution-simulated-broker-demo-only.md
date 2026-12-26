---
title: Given a demo's database, when its marker is removed between two calls, then no later call of the simulated broker changes anything
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:28.978Z'
id: SCEN-execution-simulated-broker-demo-only
type: scenario
---
Given an account with a waiting order, when the demo's marker is deleted or its table dropped and each call is made, then each fails, none as a rejection, and the records stay as they were. Given a database that never had the marker, when the simulated broker's schema is migrated, then it fails and there is no schema. Given a demo loaded with another seed than the one the broker's prices are made with, then each call fails and none as a rejection, until the seed is that one again. Given an account that is being changed, when the marker is removed meanwhile, then the removal waits.

Amounts and instruments are synthetic.