---
title: The scripted agent ends each wake with a true review
status: active
sourceFile: plugins/agent-scripted/agent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T21:02:16.000Z'
id: TEST-plugins-agent-scripted-review
type: test
---
Every script ends a scheduled and an events wake with one review of that wake's facts within the contract's limits; a fief with more than a review names stays within them and says what is left out; a review that can't be written fails nothing. The played year of the demo writes one for every wake through the core's own checks (cmd/core/playedyear_test.go).