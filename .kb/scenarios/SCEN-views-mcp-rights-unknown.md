---
title: An MCP client is told that rights can't be checked now
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on a missing SpiceDB key, 2026-12-24
  recorded_at: '2026-12-25T14:57:08.386Z'
id: SCEN-views-mcp-rights-unknown
type: scenario
---
Given a core that has no key for SpiceDB or whose SpiceDB is down, when a client calls a tool that reads the record, then the call fails and says that the core can't check what the token may read and that the reason is in the core's log, and names nothing of what is missing.