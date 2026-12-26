---
title: An upgrade of a fief's agent waits for its grant
status: active
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:35.309Z'
id: SCEN-fiefs-agent-upgrade-waits
type: scenario
---
Given a fief whose agent runs image 1
And an upgrade to image 2 that waits for its grant
When the owner approves the fief
Then they sign for image 1, and the fief's page says that the agent runs image 1
And nothing is entered, also when the upgrade is taken back
When the grant lets image 2 run
Then one upgrade is entered, from image 1 to image 2, though the plugin's generation is as it was.