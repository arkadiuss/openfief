---
title: An upgrade shows what changes in the settings
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: SCEN-plugins-cli-upgrade-settings
type: scenario
---
Given a new version whose config schema adds a required setting, removes one and changes a default, when the owner upgrades, then the CLI lists each before it asks, and a required setting without a value fails by name before anything is written.