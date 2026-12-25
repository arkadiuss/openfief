---
title: Given orders waiting at the simulated broker, when replicas ask at once or the core restarts, then each fills once and the events stay as they were
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:27.205Z'
id: SCEN-execution-simulated-broker-stored
type: scenario
---
Given an order that a day reaches, when eight replicas place orders at once on that day, then the waiting order fills once and only the orders the cash covers are taken. Given a new broker over the same records for every call, then it reports what one that ran all along would. Given a replica whose clock is a day behind, then nothing goes back. Given the demo's year played a day at a time in memory and in PostgreSQL, then both report the same. Given replicas that start at once, then one creates the schema and the others wait for it.

Amounts and instruments are synthetic.