---
title: What an agent is told
status: active
sourceFile: internal/execution/app/agentview_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:37.758Z'
id: TEST-execution-agent-view
type: test
---
Makes the answer to every error a submission can end in and to a rejected intent, and looks for any text, version or quote in it.