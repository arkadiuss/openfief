---
title: A renamed plugin is upgraded and installed across its two catalog names
status: active
sourceFile: internal/plugins/renamed_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:02:32.000Z'
id: TEST-plugins-renamed
type: test
---
With a catalog that lists one version under each name: an upgrade finds either version from either image, the plan keeps the instance and shows the institution it changes, and installing the earlier name at a later version names the later one.