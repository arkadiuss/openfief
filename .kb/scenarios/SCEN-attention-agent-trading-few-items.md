---
title: Given thousands of direct trades on one day, when the owner is told, then ten have an item each and one more counts the rest
status: active
origin:
  kind: agent
  ref: Author decisions D-260, D-272 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the second review of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T03:16:04.163Z'
id: SCEN-attention-agent-trading-few-items
type: scenario
---
Given an account with more than ten direct trades, or reports nobody can book, on one day, when the check runs, then ten have an item each and one item of the day counts the rest. Given a comparison that fails for the broker and then for the ledger, then its item isn't said again. Given two reports without a reference, then each has its own item. Given an account whose last fief is handed over, then the difference found there keeps its item. Given a fief whose value when cash left it isn't known after 15 minutes, then it has one item until that is known.