---
title: A new passkey is stored only once a passkey the owner has signed it
status: active
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:20.219Z'
id: SCEN-identity-add-passkey-signed
type: scenario
---
Given an owner session fresh from a sign-in, when it asks to add a passkey, then the browser creates one, which the core keeps aside, and the core asks a passkey the owner has on that host to sign it. When that passkey signs, then the new one is stored, announced and entered in the audit log. When the signature is for another key, by a viewer's, a removed or the new passkey, from another session or host, late or used before, then nothing is stored.