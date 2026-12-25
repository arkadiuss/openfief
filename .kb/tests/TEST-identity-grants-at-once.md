---
title: A grant that ends while it is made leaves nothing in the authorization model
status: active
sourceFile: internal/identity/app/grantrace_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-24T23:41:15.960Z'
id: TEST-identity-grants-at-once
type: test
---
Two replicas of the grant use cases over one store and one model, with one's step run inside the other's: a grant revoked, or its token, viewer, plugin or account gone, before its slow write lands; a write that lands inside a revocation; a grant given again; a holder or target deleted before the row is stored, for a grant, a new token and an invited viewer; and one that never stops changing, which is an error.