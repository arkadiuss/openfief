---
title: An owner hands a plugin the CLI installed to Git
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:24:37.000Z'
id: SCEN-plugins-cli-handover
type: scenario
---
Given a plugin installed with the CLI whose resources Git now applies without one of its egress hosts
When the owner runs openfief plugin handover and confirms
Then the host leaves the PluginGrant and the Plugin, and everything Git applied stays.