---
title: Given an intent the fief may not have, when it is submitted, then it is rejected and the provider isn't asked
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-243, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:19.387Z'
id: SCEN-execution-market-asked-last
type: scenario
---
Given intents outside the scope, off the allow-list and past the rate, when they are submitted, then each is rejected by its rule and the provider isn't asked. Given a provider that fails, when an agent sends more intents than its rate, one after another or at once, then the provider is asked no more often than the rate allows.

Amounts and instruments are synthetic.