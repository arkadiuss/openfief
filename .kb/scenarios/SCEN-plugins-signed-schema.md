---
title: A Plugin without the schema runs and its config is still checked
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:13:36.000Z'
id: SCEN-plugins-signed-schema
type: scenario
---
Given a signed image whose manifest label holds a config schema
When the owner applies a Plugin that leaves the schema out
Then the operator checks spec.config against the signed schema and runs the plugin only if it passes.