---
title: The owner kills with their passkey on PostgreSQL
status: active
sourceFile: cmd/core/kills_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-27T00:17:51.284Z'
id: TEST-core-owner-kills
type: test
---
Has an owner with a software passkey sign kills over the simulated broker and PostgreSQL: one that works, one of another scope, one the database refuses, one after the database is gone, and one with trading off. One kill runs with every connection of the core's pool taken, with trading on and off.