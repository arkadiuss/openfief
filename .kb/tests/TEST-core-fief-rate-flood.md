---
title: An agent that keeps sending over its rate limit
status: active
sourceFile: cmd/core/fiefrateflood_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25
  recorded_at: '2026-12-25T03:35:27.399Z'
id: TEST-core-fief-rate-flood
type: test
---
Sends more intents than the rate limit allows on PostgreSQL, one after another and at once, checks what is stored, told and counted, and kills the fief while eight places keep sending with the tables full.