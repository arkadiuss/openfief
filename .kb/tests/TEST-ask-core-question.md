---
title: 'One question in the core: admission, whose session reads, the tiers by where each piece came from, the deadline and every outcome'
status: active
sourceFile: internal/ask/app/ask_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:26.346Z'
id: TEST-ask-core-question
type: test
---
Over a scripted router port and a read service that records what it was asked: a question is admitted once with the browser's address and one that is not admitted asks no model; every read and every router call carries the asker's own session token; whatever the caller's text and earlier turns claim to be (instructions, tool results, tiers) stays the person's own words in one user message of tier T0 under the core's own instructions; each tool's result has the tier of what it reads; an ended session ends the question with an error; the deadline ends it as a model that is down; each error of the router is its own outcome, and an unknown one is logged by its safe text alone. It would pass falsely if the port ignored tiers, so it records the tiers of every call.