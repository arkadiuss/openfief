---
title: Given an order that may be open at a broker, when the core has no trading connection to its account, then the owner has an item for the account
status: active
origin:
  kind: agent
  ref: Author decisions D-245, D-247 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a core that starts with trading off while orders are open, 2026-12-26
  recorded_at: '2026-12-26T02:35:05.000Z'
id: SCEN-attention-orders-unwatched
type: scenario
---
Given an order that may be open at a broker, when the core runs with trading off or without that account's connection, then the owner has one item for the account that says how many orders there are. Given the connection is back or every order has ended, then the item closes.