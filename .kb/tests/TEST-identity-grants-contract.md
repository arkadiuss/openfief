---
title: SpiceDB takes a relationship once a call, and a grant that ended twice is revoked again
status: active
sourceFile: internal/identity/spicedb/grants_contract_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-25T01:45:46.830Z'
id: TEST-identity-grants-contract
type: test
---
Under task test:authz, against a real SpiceDB: writing or removing one grant twice in a call is refused as invalid, which the in-memory fakes repeat; and revoking a grant whose history names it twice removes the relationship still held and succeeds.