---
title: What is told of each event, and what fails a change
status: active
sourceFile: internal/orchestration/app/telling_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the wake events are orchestration''s'
  recorded_at: '2027-01-02T00:12:38.000Z'
id: TEST-orchestration-telling
type: test
---
Each kind of event an agent hears of is made into its event, and a change fails when that can't be stored.