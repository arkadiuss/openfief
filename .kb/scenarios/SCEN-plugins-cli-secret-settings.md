---
title: A setting marked secret stays hidden
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: SCEN-plugins-cli-secret-settings
type: scenario
---
Given a plugin whose schema marks a setting as secret and an instance whose config holds it, when the owner upgrades or exports, then the value is shown as (secret), and --export refuses to write it.