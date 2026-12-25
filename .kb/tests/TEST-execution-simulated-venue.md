---
title: Table tests of the simulated venue's calendar and of a turnover's days
status: active
sourceFile: internal/execution/simulatedvenue_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-233, D-248, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:27:12.826Z'
id: TEST-execution-simulated-venue
type: test
---
Checks a week with Christmas in it, a price's age by the venue's sessions, the weekend the clocks go back, the 20 days before a weekday and a weekend, and which delivered days a turnover has.