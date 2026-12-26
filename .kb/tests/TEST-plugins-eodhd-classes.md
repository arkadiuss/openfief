---
title: eodhd prices holdings first
status: active
sourceFile: plugins/eodhd/classes_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:14:00.955Z'
id: TEST-plugins-eodhd-classes
type: test
---
Runs a quota short at each place of a sync with holdings, a fief's instruments and watched ones, and reads a request without marks. Instruments are synthetic.