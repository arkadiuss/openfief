---
title: A core starts after a view plugin was replaced
status: active
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T23:29:44.530Z'
id: SCEN-identity-view-plugins-after-sweep
type: scenario
---
Given a view plugin that was replaced while the core was down, when the core starts, then the new one is told to try again until the old one's grants have ended, and the owner's browser is served meanwhile. Given the old one's token was checked before, then it opens nothing for the new one.