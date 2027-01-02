---
title: A refused upgrade shows while the old version stays ready
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:55:45.000Z'
id: SCEN-plugins-up-to-date
type: scenario
---
Given a plugin that runs and is up to date
When its Plugin asks for an image the operator refuses
Then UpToDate is False with the reason and the old version stays Ready.