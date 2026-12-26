---
title: A core with an old sight of a fief's agent
status: active
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:38.902Z'
id: SCEN-fiefs-agent-upgrade-old-sight
type: scenario
---
Given a fief whose agent was upgraded to image 2, as another core entered
When a core whose watch still has image 1 looks
Or a core goes on that read an image before others were entered
Or the API server doesn't answer
Then it enters nothing.