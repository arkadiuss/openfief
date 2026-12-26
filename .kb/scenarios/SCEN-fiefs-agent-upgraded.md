---
title: The agent of an active fief is upgraded
status: active
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day
  recorded_at: '2026-12-26T15:36:59.800Z'
id: SCEN-fiefs-agent-upgraded
type: scenario
---
Given an active fief whose agent runs image 1
When its plugin is upgraded to image 2 under the same install
Then the fief stays active with no approval
And its page says that the agent runs image 2
And its history and the audit log have one entry of the upgrade, however many cores run.