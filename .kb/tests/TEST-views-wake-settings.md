---
title: Wake settings reach the core as they were sent, and values that are none reach none
status: active
sourceFile: internal/views/connectapi/fiefchanges_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304 and D-260, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T07:58:08.000Z'
id: TEST-views-wake-settings
type: test
---
Over the FiefChangeService with fake ports: a part left out stays out, a price move of none is its own value, and a cadence, weekday or percentage that says nothing is refused before the core.