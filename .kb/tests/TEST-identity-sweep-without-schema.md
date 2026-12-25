---
title: A sweep against a SpiceDB without a schema leaves the reconcile free
status: active
sourceFile: internal/identity/spicedb/grants_contract_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings I-1 to I-4, 2026-12-25
  recorded_at: '2026-12-25T05:10:20.575Z'
id: TEST-identity-sweep-without-schema
type: test
---
Under task test:authz, against a real SpiceDB that holds no schema: the sweep ends the grant in the table and reports that SpiceDB alone may still hold it, and the reconcile writes the schema, after which a check is answered.