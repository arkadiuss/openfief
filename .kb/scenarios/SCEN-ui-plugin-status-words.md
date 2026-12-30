---
title: A plugin that can't run says why
status: active
origin:
  kind: agent
  ref: Author decisions D-310 and D-312 in docs/DESIGN.md, 2026-12-30
  recorded_at: '2026-12-30T11:20:48.000Z'
id: SCEN-ui-plugin-status-words
type: scenario
---
Given a plugin whose image's signature can't be verified, when the owner opens the Plugins page, then its status reads Blocked with the reason and the command that shows the details; when a read session opens it, then it reads that only the owner can do this.