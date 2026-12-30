---
title: Given a synced Ghostfolio, when the record lists no account, then a sync changes nothing
status: active
origin:
  kind: agent
  ref: Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session
  recorded_at: '2026-12-29T23:31:41.561Z'
id: SCEN-views-ghostfolio-no-accounts-empties-nothing
type: scenario
---
Given a Ghostfolio the view filled, when its grants end and the record lists no account, then the next sync deletes no activity and no balance. The deletion of the last account is therefore not cleaned up there.