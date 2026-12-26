---
title: Given an upgrade waits for its approval, when an outage stops the plugin and passes, then the version that ran runs again
status: active
origin:
  kind: agent
  ref: Author decisions D-16 and D-27 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T18:52:22.000Z'
id: SCEN-operator-runs-again-after-outage
type: scenario
---
Given a plugin runs and its upgrade waits for approval, when the cluster can't be read, a foreign object is in the way or the signature can't be checked, then nothing runs and the status names the version that ran last. When that has passed, then that version runs again within a minute. When its grant is taken back meanwhile, then nothing does.