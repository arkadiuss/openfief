---
title: The config is checked against the signed schema, with or without a copy in the Plugin
status: active
sourceFile: internal/plugins/operator/schema_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:13:36.000Z'
id: TEST-plugins-signed-schema
type: test
---
testSignedSchema runs Plugins with and without a copy of the signed config schema on envtest: both run, removing the copy leaves the Deployment as it is, a config the signed schema rejects and a copy that differs are refused. TestDecideDeclaredSchema checks the same comparison as a pure table.