---
title: A value marked secret is never printed
status: active
sourceFile: internal/plugins/cli/export_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: TEST-plugins-cli-secret-settings
type: test
---
Runs cli.Run with a config holding a value the schema marks writeOnly: the summary, the error of a rejected config and the refused --export hold no such value.