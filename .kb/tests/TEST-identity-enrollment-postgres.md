---
title: Signed passkeys and links come out of PostgreSQL as they went in, and are stored whole or not at all
status: active
sourceFile: internal/identity/postgres/enrollment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:14.871Z'
id: TEST-identity-enrollment-postgres
type: test
---
Under task test:pg: a passkey and a viewer's link kept aside in a ceremony verify after a round trip; the announcement is stored with the passkey, and with the audit log down nothing is; a signature works once; and the table refuses a signing ceremony without a session.