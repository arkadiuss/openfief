---
title: The calls that list and cancel links
status: active
sourceFile: internal/identity/connectapi/enrollment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:17:23.682Z'
id: TEST-identity-links-api
type: test
---
ListEnrollmentLinks and CancelEnrollmentLink over Connect, as the built-in UI calls them: they show only the owner's own links that a session issued, each with its signer, cancel one once, and refuse a demo session, an invitation and the command line's link.