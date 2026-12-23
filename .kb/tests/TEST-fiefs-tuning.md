---
title: Table tests of Settings.Loosens and Fief.ChangeSettings
status: active
sourceFile: internal/fiefs/tuning_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:07.815Z'
id: TEST-fiefs-tuning
type: test
---
Changes a fief's gains setting, ceiling and drawdown limit in every direction, alone and mixed, with and without an approval; narrows the drawdown limit to just under, at and past the fief's fall; and refuses settings a new fief couldn't have, a ceiling below the lease compounding raised, a narrowing with no valuation and loosening a suspended fief's, which it checks is only ever tightened.