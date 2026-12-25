---
title: A fief ends while the core can't read the plugins
status: active
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T17:43:16.244Z'
id: SCEN-identity-fief-ends-without-plugins
type: scenario
---
Given a core that can't read the installed plugins, when a fief's lease ends, then SpiceDB holds no agent of it once its job or the repair ran. Given a leased fief then, its agent stays as SpiceDB has it, and the write is reported as unfinished.