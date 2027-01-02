---
title: The stored closes are read around the moments, once a request, with their checks
status: active
sourceFile: internal/fiefs/app/closes_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-246, D-278
  recorded_at: '2027-01-02T06:15:37.000Z'
id: TEST-fiefs-app-stored-closes
type: test
---
Over fake ports: the days read, the checks after the prices, one read under ReadingClosesOnce, older days read again, and nothing kept of a read that failed.