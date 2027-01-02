---
title: Refused kill, sale and revocation signatures are entered in the audit log
status: active
sourceFile: internal/identity/app/refusedsignatures_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The review of alpha.4 on refused kill, sale and revocation signatures that left no audit entry
  recorded_at: '2027-01-01T18:01:55.000Z'
id: TEST-identity-refused-signature-audit
type: test
---
Hands in what doesn't sign a kill, a sale or a revocation and checks the one refused entry and what it names, that a call without the session or the ceremony leaves none, that a blocked audit log doesn't delay the kill's refusal, and that a failed write leaves the refusal standing and is told.