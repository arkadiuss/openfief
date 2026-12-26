---
title: Given an agent under test, when it sends what the contract doesn't allow, then its test shows it
status: active
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: SCEN-sdk-go-agenttest
type: scenario
---
Given an agent that runs against the stand-in core, when it sends an intent without a limit price or with any other part missing or malformed, then the intent is refused as invalid. Given it asks for the prices of an instrument its fief neither lists nor holds, or calls after its wake ended, then it is refused.