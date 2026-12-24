---
title: Approvals and enrollments refuse each other's signatures
status: active
sourceFile: internal/identity/app/approvalenrollment_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:24.722Z'
id: TEST-identity-signature-separation-app
type: test
---
In one session, an approval's ceremony or its assertion adds no passkey and issues no link, and a new passkey's or a link's approves nothing: the request stays open.