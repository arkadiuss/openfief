---
title: An owner upgrades a plugin the catalog renamed
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:02:32.000Z'
id: SCEN-plugins-renamed
type: scenario
---
Given an instance of treasury-bonds and a catalog whose newer release names the plugin pl-treasury-bonds, when the owner upgrades the instance to that release, then it finds the renamed image, keeps the instance's name and shows the institution that changes.