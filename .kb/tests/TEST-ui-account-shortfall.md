---
title: An account that is behind says in words what is missing, and its lots tab lists the lots open today
status: active
sourceFile: internal/views/ui/shortfall_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the account page showed an old date and never said why; D-36 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:21:21.000Z'
id: TEST-ui-account-shortfall
type: test
---
Serves the account's page over fakes with a fixed day, with and without missing inputs and with and without a picked date.