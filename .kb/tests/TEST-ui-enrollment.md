---
title: The settings add a passkey in two signed steps and show a link only once it is signed
status: active
sourceFile: internal/views/ui/enrollment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:18.846Z'
id: TEST-ui-enrollment
type: test
---
Over the UI's fake core: the three calls that add a passkey relay creation options, then the name and host to sign, then the signature, and set no cookie; a refused signature shows its reason; the link form shows host and expiry with no link, and the signature shows the link once; a read session and none get nowhere. In Chromium with a virtual authenticator, addPasskey in scripts/ui-browser.mjs does both.