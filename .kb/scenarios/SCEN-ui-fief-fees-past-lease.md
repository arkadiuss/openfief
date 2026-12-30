---
title: Given an active fief whose fees took it past its lease, when the owner opens it, then the page says why it can't buy
status: active
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T15:01:43.108Z'
id: SCEN-ui-fief-fees-past-lease
type: scenario
---
Given an active fief whose usage is above its lease, then its page says so. Given a suspended fief past its lease, then its page says why it is suspended instead.

Amounts and instruments are synthetic.