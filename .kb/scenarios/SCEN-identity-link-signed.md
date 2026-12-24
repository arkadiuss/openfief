---
title: An enrollment link is issued only once a passkey the owner has signed exactly it
status: active
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:21.865Z'
id: SCEN-identity-link-signed
type: scenario
---
Given an owner session fresh from a sign-in, when it asks for a link for another host or a viewer's invitation, then the core issues none and asks a passkey the owner has to sign that kind, origin, expiry and, for a viewer, name and grants. When it signs, then exactly that link is issued, once.