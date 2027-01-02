---
title: An owner exports an upgrade for Git
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: SCEN-plugins-cli-export
type: scenario
---
Given an installed instance and a newer version of its plugin, when the owner runs openfief plugin upgrade --export, then the new Plugin and PluginGrant are written as YAML, the changes of permissions and settings go to standard error, and nothing in the cluster changes.