---
title: Given an intent that waited for the owner, when they approve it and a rule's data is missing, then the approval isn't taken
status: active
origin:
  kind: agent
  ref: Proposal P-85 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:14:51.715Z'
id: SCEN-execution-approval-not-taken
type: scenario
---
Given a buy that waited for the owner, when they approve it while its instrument has no quote, or one in another currency than its limit, or only a price six trading days old, which the result tells from no quote and gives with its age, or its turnover couldn't be read, or neither is there, and no rule denies it, then the approval is not taken: the result names each rule that couldn't be checked and the data it lacked, and the intent is as it was, awaiting approval with no second decision and its reservation open; when the owner approves it again with the data back, then it is routed. The same missing data denies an intent when it is sent.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.