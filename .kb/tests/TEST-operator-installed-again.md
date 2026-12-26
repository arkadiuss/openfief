---
title: The operator gives a plugin installed again an identity of its own
status: active
sourceFile: internal/plugins/operator/reinstall_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review finding N-1 on a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T15:32:34.000Z'
id: TEST-operator-installed-again
type: test
---
Over envtest's API server, which collects nothing by itself: a plugin deleted and installed again under its name, with the old ServiceAccount held for a while, and a token of the old one.