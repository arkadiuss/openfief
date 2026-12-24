---
title: A fresh session alone adds no passkey and makes no link; only the owner's signature of exactly it does
status: active
sourceFile: internal/identity/app/enrollment_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:13.037Z'
id: TEST-identity-enrollment-app
type: test
---
Over in-memory stores, the real go-webauthn ceremonies and software authenticators: a session fresh from a login is refused both; a signature adds exactly the key and the link it is for, once, in its session, on its host and in time; an assertion of another key, of a removed passkey, a viewer's, the demo's, of a login, a check or the other kind of signature, without user verification, by the new key itself or over a changed pending record is refused and stores nothing; every new owner passkey is recorded with how it was added; and who may dismiss it.