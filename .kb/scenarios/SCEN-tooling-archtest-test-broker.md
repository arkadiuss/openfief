---
title: Given a program and a test that import the tests' broker, when the architecture tests run, then only the program's import fails them
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:13.392Z'
id: SCEN-tooling-archtest-test-broker
type: scenario
---
Given a made-up repository in which a command's main file and another command's test import internal/execution/brokertest, when the rule runs, then it names the first command's import and nothing else.