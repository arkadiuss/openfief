---
title: Signing in leads to the page that was asked for, and only to a page of the UI
status: active
sourceFile: internal/views/ui/afterlogin_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief for the return after login, 2026-12-24
  recorded_at: '2026-12-24T16:02:01.175Z'
id: TEST-ui-after-login
type: test
---
Table tests of the address check with other hosts, schemes, //, backslashes, encoded slashes and controls, hidden steps, parts of pages, paths that sign in or out and the overview's question; then through the UI's handler and a fake core: a page without a session, with an ended one and from an htmx part, the passkey button and the demo form that carry the page and a demo login that opens it, and a link from another site signed in and signed out.