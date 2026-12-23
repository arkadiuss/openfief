---
title: Table tests of a fief's terms, mode, reactivation mode, compounding gains and drawdown limit
status: active
sourceFile: internal/fiefs/settings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:08.521Z'
id: TEST-fiefs-settings
type: test
---
Approves fiefs with every mode, gains setting, ceiling and drawdown limit, and without a passkey approval; changes the mode between every pair of the four with and without an approval, active and suspended; reactivates a suspended fief into every mode, with and without an approval; checks the suggested drawdown limit; reserves in draft_only; compounds gains up to a ceiling after filling the shortfall and refuses a lease change above it; checks a drawdown at, above and past the limit, at 100%, for an active and a killed fief and refuses bad inputs.