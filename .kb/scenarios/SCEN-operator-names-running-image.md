---
title: Given a plugin that runs, when another image replaces it, then its status never names an image that doesn't run
status: active
origin:
  kind: agent
  ref: Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:59:23.000Z'
id: SCEN-operator-names-running-image
type: scenario
---
Given a plugin whose image changes, when the status can't be emptied, then the Deployment keeps its image; when the allow-list or the status can't be written afterwards, then the status names no running image and says which ran last; when a pod of the new image was made, then the status names it. When the image stays, then the status goes on naming it. Given an order that waits while its agent's plugin names none, then it is neither sent nor ended, and goes out once the version that runs may trade.