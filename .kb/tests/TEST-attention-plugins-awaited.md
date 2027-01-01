---
title: A starting core warns of no unread plugins
status: active
sourceFile: cmd/core/attentionstart_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The review of alpha.4 found a warning of an unclassified error at every start of the core, from checks that ran before the installed plugins were read
  recorded_at: '2027-01-01T21:22:50.000Z'
id: TEST-attention-plugins-awaited
type: test
---
A core whose installed plugins are never read runs its attention checks: none is logged as failed until it has run for five minutes, and then the line says that the plugins aren't known. A check that fails for another reason still fails at once.