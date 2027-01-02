---
title: Every upgrade says how the settings change
status: active
sourceFile: internal/plugins/cli/export_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: TEST-plugins-cli-upgrade-settings
type: test
---
Runs cli.Run over two signed versions with config schemas: an upgrade shows added, removed, changed and newly required settings and what the new grant approves again before it asks, says when the installed schema can't be read, and fails naming a required setting without a value, writing nothing.