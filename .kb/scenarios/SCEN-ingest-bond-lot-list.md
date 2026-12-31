---
title: Given a list with one wrong line, when it is sent, then no lot of it is booked
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:36:13.735Z'
id: SCEN-ingest-bond-lot-list
type: scenario
---
Given two lots that keep the rules, when the list is sent twice, then both are booked once, each time in one batch. Given a third line that breaks a rule, then nothing reaches the connector.

Amounts and instruments are synthetic.