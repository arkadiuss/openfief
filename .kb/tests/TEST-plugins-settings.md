---
title: Settings read from config schemas
status: active
sourceFile: internal/plugins/settings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: TEST-plugins-settings
type: test
---
Table tests of DiffSettings, MissingSettings and SecretSettings over synthetic schemas: nested and listed settings, changes of type and default, newly required, other differences, missing values and secret marks.