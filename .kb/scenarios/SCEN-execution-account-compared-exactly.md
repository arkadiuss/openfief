---
title: Given an account whose ledger has 12 units, when the broker says 13, then a difference of no fief is announced
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:57.149Z'
id: SCEN-execution-account-compared-exactly
type: scenario
---
Given an account whose ledger has 12 units and 1,000 PLN, 10 units and 800 PLN of them its fiefs', when the broker has 13 units, or 11, or another sum of at least 800 PLN, then the difference is announced once it has stayed and no fief is suspended; when it has 9 units, or 799.99 PLN, then every fief with units, or with cash left to spend, is suspended; when an order of a fief explains the units or the cash, then only what differs in that order is found.