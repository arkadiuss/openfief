---
title: The kill pages over a fake core
status: active
sourceFile: internal/views/ui/kills_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T22:21:56.787Z'
id: TEST-ui-owner-kills
type: test
---
Opens the pages, begins and finishes kills as the page's script does, with each outcome, each refusal, a lost answer, no passkey and trading off, and as everyone who isn't the owner. The browser checks kill with a virtual authenticator.