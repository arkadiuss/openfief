---
title: Attention checks of a core that hasn't read its plugins
status: active
origin:
  kind: agent
  ref: The review of alpha.4 found a warning of an unclassified error at every start of the core, from checks that ran before the installed plugins were read
  recorded_at: '2027-01-01T21:22:50.000Z'
id: SCEN-attention-plugins-awaited
type: scenario
---
Given a core that started less than five minutes ago and has not read the installed plugins,
When its attention checks run,
Then a check that needs the plugins changes no item and logs no failure,
And after five minutes the failure is logged and names the plugins.