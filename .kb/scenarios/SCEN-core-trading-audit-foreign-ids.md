---
title: An ID that is a text stays out of the audit log
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:06.505Z'
id: SCEN-core-trading-audit-foreign-ids
type: scenario
---
Given an agent whose intent's ID is a sentence and a broker whose execution ID has a space, when they are entered, then the entries name both by a hash and hold no text.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.