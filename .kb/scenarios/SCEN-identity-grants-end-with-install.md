---
title: A view plugin is uninstalled and installed again while the core is down
status: active
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T21:51:03.522Z'
id: SCEN-identity-grants-end-with-install
type: scenario
---
Given a view plugin with grants of accounts and theses, when it is uninstalled and one is installed under its name while the core is down, then the next start ends the grants and the new one reads nothing until the owner grants it. Given a plugin that stayed, then its grants stay.