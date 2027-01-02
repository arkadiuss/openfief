---
title: The owner reads and sets what wakes a fief's agent, all of it or none
status: active
sourceFile: cmd/core/wakesettings_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304 and D-260, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T07:58:08.000Z'
id: TEST-orchestration-wake-settings
type: test
---
On a disposable PostgreSQL, the owner reads the defaults, sets the schedule, the cap and the price move, and sets them again, with one audit entry for each that changed; a change with a value that is refused, or that fails part way, leaves all three as they were and says why.