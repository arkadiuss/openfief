---
title: The image that a fief's agent runs
status: active
fact_kind: subject
subject_key: fiefs.agent_running_image
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:23.049Z'
id: FACT-SUBJECT-FIEFS-AGENT-RUNNING-IMAGE
type: fact
---
The version of the agent's plugin that the operator verified and runs, status.deployed of its resource. While an upgrade waits for its grant or was refused, it is the version before. There is none while no version runs.