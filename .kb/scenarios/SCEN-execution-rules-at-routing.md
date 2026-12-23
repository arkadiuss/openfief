---
title: Given an intent that waited for the owner, when they approve it, then the rules check it once more and a denial releases it
status: active
origin:
  kind: agent
  ref: Proposals P-82 and P-85 in docs/proposals/control-plane.md (commit e175d54f), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T17:24:33.684Z'
id: SCEN-execution-rules-at-routing
type: scenario
---
Given an intent that waited for the owner in approve-each mode, a buy whose own reservation leaves the lease too little for it again, or a sale of every unit held, when the owner approves it and no rule denies it now, then it is routed, its own reservation and its own submission not counting against it, with a second decision that allows it; when the quote moved past the band, there is no quote or activity to read, the agent sent the limit's number of intents since, or another reservation leaves the lease too little, then it is released with no route, its second decision naming each rule that denied, its first decision unchanged and its reservation still open to release; with no policy, no rules, no state, no fief or its reservation gone, the approval fails and the intent keeps waiting; an intent routed at once in autotrade or placed by hand has no second decision, and a sell-all's awaiting intent can't be approved.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.