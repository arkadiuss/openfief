---
title: Given a rule without what it must read, when an intent is evaluated, then missing state denies naming the rule and bad parameters fail the evaluation
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-243 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the rule types and its ruling that a price band with no current quote denies (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T10:25:50.986Z'
id: SCEN-execution-rule-fails-closed
type: scenario
---
Given a policy of the six rules, when there is no quote from the current trading day, no turnover of the last 20, no time, no activity or no fief, then the decision is a deny naming each rule that lacked it; when a rule's parameters are missing, unreadable, negative, out of range, zero where the rule needs more or not its own, then the policy can't be made and an evaluation fails with ErrInvalidDecision.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.