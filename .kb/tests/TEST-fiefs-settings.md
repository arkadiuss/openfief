---
title: Table tests of a fief's terms, mode, compounding gains, drawdown limit and sell-all
status: active
sourceFile: internal/fiefs/settings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:03.188Z'
id: TEST-fiefs-settings
type: test
---
Approves fiefs with every mode, gains setting, ceiling and drawdown limit, and without a passkey approval; changes the mode between every pair of the four with and without an approval and of a suspended fief; reserves in draft_only; compounds gains up to a ceiling after filling the shortfall and refuses a lease change above it; checks a drawdown at, above and past the limit for an active and a killed fief and refuses bad inputs; sells all of a suspended and a revoked fief at its full lease, twice, and refuses a sell-all without an approval, an ID, a limit or in another state.