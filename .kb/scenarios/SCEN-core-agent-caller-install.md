---
title: Given an agent installed again, when the install before calls, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: SCEN-core-agent-caller-install
type: scenario
---
Given a plugin that may use agent, when it calls with its token, then it is known as that install. When the token is of an earlier install, of a plugin being uninstalled, of one without the capability or of no plugin, or a script token, then it is refused, also when the core doesn't trade. When the API server and the watch name different installs, then nobody is let in until they agree.