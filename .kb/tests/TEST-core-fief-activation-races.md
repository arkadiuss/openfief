---
title: Two cores activate a fief while a kill, a removed passkey, approvals taken back, the switch or another install comes
status: active
sourceFile: cmd/core/fiefactivationraces_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T07:35:26.000Z'
id: TEST-core-fief-activation-races
type: test
---
Over PostgreSQL, with a real signed approval: two cores make their rounds while each of these comes a little before or after. The fief is made active once at most, its state fits what came, a later round changes nothing, and no core logs a failure without a name.